// Package transport translates HTTP into service calls; no business logic.
// It is a small REST API in the style of S3:
//
//	PUT    /bucket[?versioning=on&policy=ec]   create bucket
//	PUT    /bucket/key                         upload object
//	GET    /bucket/key[?versionId=]            download
//	DELETE /bucket/key[?versionId=]
//	GET    /bucket?prefix=&after=&limit=       list
//	POST   /bucket/key?uploads                 start multipart
//	PUT    /bucket/key?uploadId=&partNumber=   upload part
//	POST   /bucket/key?uploadId=               complete (body: JSON list of ETags)
//	POST   /_admin/{kill|revive}?node=, /_admin/repair, /_admin/gc
package transport

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"prototypes/24-object-storage/internal/domain"
	"prototypes/24-object-storage/internal/service"
)

const maxBody = 32 << 20

func Handler(s *service.Objects) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if rest, ok := strings.CutPrefix(path, "_admin/"); ok {
			admin(s, w, r, rest)
			return
		}
		bucket, key, _ := strings.Cut(path, "/")
		q := r.URL.Query()
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		if err != nil {
			http.Error(w, "EntityTooLarge", http.StatusRequestEntityTooLarge)
			return
		}
		switch {
		case bucket == "":
			http.Error(w, "bucket name required", 400)
		case key == "" && r.Method == "PUT":
			b := domain.Bucket{Name: bucket, Versioning: q.Get("versioning") == "on", Policy: domain.Replicated}
			if q.Get("policy") == "ec" {
				b.Policy = domain.Erasure
			}
			reply(w, b, s.CreateBucket(b))
		case key == "" && r.Method == "GET":
			limit, _ := strconv.Atoi(q.Get("limit"))
			if limit <= 0 {
				limit = 100
			}
			keys, next, err := s.List(bucket, q.Get("prefix"), q.Get("after"), limit)
			reply(w, map[string]any{"keys": keys, "next": next}, err)
		case key == "":
			http.Error(w, "method not allowed", 405)
		case r.Method == "POST" && q.Has("uploads"):
			id, err := s.InitMultipart(bucket, key, r.Header.Get("Content-Type"))
			reply(w, map[string]string{"uploadId": id}, err)
		case r.Method == "PUT" && q.Has("uploadId"):
			num, err := strconv.Atoi(q.Get("partNumber"))
			if err != nil || num < 1 {
				http.Error(w, "bad partNumber", 400)
				return
			}
			tag, err := s.UploadPart(q.Get("uploadId"), num, body)
			reply(w, map[string]string{"etag": tag}, err)
		case r.Method == "POST" && q.Has("uploadId"):
			var etags []string
			if err := json.Unmarshal(body, &etags); err != nil || len(etags) == 0 {
				http.Error(w, "body must be a JSON array of ETags", 400)
				return
			}
			v, err := s.CompleteMultipart(q.Get("uploadId"), etags)
			reply(w, v, err)
		case r.Method == "PUT":
			v, err := s.Put(bucket, key, r.Header.Get("Content-Type"), body)
			reply(w, v, err)
		case r.Method == "GET":
			data, v, st, err := s.Get(bucket, key, q.Get("versionId"))
			if err != nil {
				reply(w, nil, err)
				return
			}
			w.Header().Set("ETag", `"`+v.ETag+`"`)
			w.Header().Set("X-Version-Id", v.VersionID)
			w.Header().Set("X-Nodes-Read", strconv.Itoa(st.NodesRead))
			w.Header().Set("X-Reconstructed", strconv.FormatBool(st.Reconstructed))
			// Never let a browser interpret stored bytes as HTML.
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Write(data)
		case r.Method == "DELETE":
			reply(w, map[string]string{"deleted": key}, s.Delete(bucket, key, q.Get("versionId")))
		default:
			http.Error(w, "method not allowed", 405)
		}
	})
}

func admin(s *service.Objects, w http.ResponseWriter, r *http.Request, cmd string) {
	if r.Method != "POST" {
		http.Error(w, "POST only", 405)
		return
	}
	switch cmd {
	case "kill", "revive":
		n := s.Data.Node(r.URL.Query().Get("node"))
		if n == nil {
			http.Error(w, "no such node", 404)
			return
		}
		n.SetAlive(cmd == "revive")
		reply(w, map[string]any{"node": n.ID, "alive": n.Alive()}, nil)
	case "repair":
		reply(w, s.Repair(), nil)
	case "gc":
		swept, reclaimed, err := s.GC()
		reply(w, map[string]any{"sweptBlobs": swept, "reclaimedBytes": reclaimed}, err)
	default:
		http.NotFound(w, r)
	}
}

func reply(w http.ResponseWriter, v any, err error) {
	if err != nil {
		code := 500
		switch {
		case errors.Is(err, domain.ErrNoBucket), errors.Is(err, domain.ErrNoKey), errors.Is(err, domain.ErrNoUpload):
			code = 404
		case errors.Is(err, domain.ErrExists):
			code = 409
		case errors.Is(err, domain.ErrInvalidPart):
			code = 400
		}
		http.Error(w, err.Error(), code)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
