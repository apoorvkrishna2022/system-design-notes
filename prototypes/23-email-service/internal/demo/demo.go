package demo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/filter"
	"prototypes/23-email-service/internal/lsm"
	"prototypes/23-email-service/internal/mime"
	"prototypes/23-email-service/internal/queue"
	"prototypes/23-email-service/internal/repository"
	"prototypes/23-email-service/internal/smtp"
	"prototypes/23-email-service/internal/websocket"
)

const (
	alice = "alice@alpha.test"
	carol = "carol@alpha.test"
	bob   = "bob@beta.test"
	dan   = "dan@beta.test"
)

func section(title string) { fmt.Printf("\n=== %s ===\n", title) }

func subjects(list []domain.Summary) string {
	var s []string
	for _, m := range list {
		s = append(s, fmt.Sprintf("%q", m.Subject))
	}
	return "[" + strings.Join(s, ", ") + "]"
}

// run carries state between scenarios and remembers the first error.
type run struct {
	*World
	a, b   *Node
	base   string // HTTP address
	report []byte
	first  domain.Email // alice's report to bob
	err    error
}

func (r *run) check(err error) {
	if err != nil && r.err == nil {
		r.err = err
	}
}

func (r *run) send(n *Node, dr domain.Draft) domain.Email {
	e, err := n.Mail.Send(dr)
	r.check(err)
	return e
}

func (r *run) list(n *Node, user, folder, filter string) []domain.Summary {
	l, err := n.Mail.Page(user, folder, filter, "", 0)
	r.check(err)
	return l
}

func (r *run) get(n *Node, user, id string) domain.Email {
	e, err := n.Mail.Get(user, id)
	r.check(err)
	return e
}

// smtpTo delivers a raw message straight to beta, bypassing alpha's queue.
func (r *run) smtpTo(raw []byte) error {
	_, err := (&smtp.Client{}).Send(r.b.SMTP.Addr(), alice, []string{bob}, raw)
	return err
}

// Run executes every scenario.
func Run(w *World) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: w.Handler, ReadHeaderTimeout: time.Second}
	go srv.Serve(ln)
	defer srv.Close()
	r := &run{World: w, a: w.Alpha, b: w.Beta, base: ln.Addr().String(),
		report: []byte("quarterly numbers: everything is up\n" + strings.Repeat("row,42\n", 2000))}
	for _, step := range []func(){r.sendAndPush, r.shortCircuit, r.retries, r.bounces, r.duplicates, r.protection,
		r.foldersAndThreads, r.dedup, r.search, r.failover, r.longPoll, r.restart, r.storage} {
		step()
		if r.err != nil {
			return r.err
		}
	}
	return nil
}

func (r *run) sendAndPush() {
	section("1. alice@alpha -> bob@beta: queue, SMTP over TCP, WebSocket push")
	ws, br, err := websocket.Dial(r.base, "/v1/ws?user="+bob)
	if err != nil {
		r.check(err)
		return
	}
	defer ws.Close()
	var transcript []string
	r.a.Client.Trace = func(s string) { transcript = append(transcript, s) }
	r.first = r.send(r.a, domain.Draft{From: alice, To: []string{bob}, Subject: "Quarterly report",
		Body:        "Hi Bob, the report is attached.\n.a line starting with a dot survives\nAlice",
		Attachments: []domain.Attachment{{Name: "report.csv", Data: r.report}}})
	_, push, err := websocket.ReadFrame(br)
	r.check(err)
	r.Settle()
	r.a.Client.Trace = nil
	for _, l := range transcript {
		fmt.Println("   ", l)
	}
	fmt.Printf("bob's browser received a WebSocket frame: %s\n", push)
	inbox := r.list(r.b, bob, domain.Inbox, "")
	if len(inbox) == 0 {
		r.check(errors.New("nothing arrived"))
		return
	}
	mail := r.get(r.b, bob, inbox[0].ID)
	data, err := r.b.Mail.Attachment(bob, mail.ID, 0)
	r.check(err)
	fmt.Printf("attachment %s: %d bytes, base64 on the wire %d chars, identical after decode: %v\n",
		mail.Attachments[0].Name, len(data), len(mime.Base64Encode(r.report)), bytes.Equal(data, r.report))
	fmt.Println("dot line intact:", strings.Contains(mail.Body, "\n.a line"), "| alice's Sent:", subjects(r.list(r.a, alice, domain.Sent, "")))
}

func (r *run) shortCircuit() {
	section("2. Same domain short-circuit: alice -> carol (no SMTP)")
	n := 0
	r.a.Client.Trace = func(string) { n++ }
	r.send(r.a, domain.Draft{From: alice, To: []string{carol}, Subject: "Lunch?", Body: "lunch tomorrow at noon"})
	r.a.Client.Trace = nil
	fmt.Printf("carol's inbox %s, SMTP lines exchanged: %d\n", subjects(r.list(r.a, carol, domain.Inbox, "")), n)
}

func (r *run) retries() {
	section("3. Recipient server down: retries with exponential backoff")
	addr := r.b.SMTP.Addr()
	r.b.SMTP.Close()
	raw, err := r.a.Mail.Render(r.first)
	r.check(err)
	fmt.Println("without a queue (send inline):", r.smtpTo(raw), "-> the mail would be lost")
	began := time.Now()
	r.a.Mail.OnAttempt = func(_ domain.Outbound, attempt int, err error) {
		status := "delivered"
		if err != nil {
			status = "failed, will retry"
		}
		fmt.Printf("    t=%4dms attempt %d: %s\n", time.Since(began).Milliseconds(), attempt, status)
	}
	r.send(r.a, domain.Draft{From: alice, To: []string{bob}, Subject: "Are you there?", Body: "are we still on for the call"})
	time.Sleep(500 * time.Millisecond)
	fmt.Println("    queue depth while beta is down:", r.a.Queue.Depth(), "(this is the metric to alert on)")
	server, err := smtp.Listen(addr, r.b.Mail)
	if err != nil {
		r.check(err)
		return
	}
	r.b.SMTP = server
	fmt.Println("    beta.test is back")
	r.Settle()
	r.a.Mail.OnAttempt = nil
}

func (r *run) bounces() {
	section("4. Permanent failure (5xx): bounce at once, no retries")
	r.send(r.a, domain.Draft{From: alice, To: []string{"nobody@beta.test"}, Subject: "typo", Body: "hello"})
	r.Settle()
	if inbox := r.list(r.a, alice, domain.Inbox, ""); len(inbox) > 0 {
		e := r.get(r.a, alice, inbox[0].ID)
		fmt.Println(e.Subject, "|", e.Body)
	}
}

func (r *run) duplicates() {
	section("5. At-least-once delivery: the same message arrives twice")
	raw, err := r.a.Mail.Render(r.first)
	r.check(err)
	before := len(r.list(r.b, bob, domain.Inbox, ""))
	for range 2 {
		r.check(r.smtpTo(raw))
	}
	fmt.Printf("bob's inbox before %d, after two redeliveries %d (deduplicated on Message-Id)\n", before, len(r.list(r.b, bob, domain.Inbox, "")))
}

func (r *run) protection() {
	section("6. Spam, virus, forged sender, rate limit")
	r.send(r.a, domain.Draft{From: alice, To: []string{bob}, Subject: "FREE money", Body: "click here now to claim your free prize"})
	r.Settle()
	forged := mime.Message{Headers: map[string]string{"Message-Id": "<x@evil.test>", "From": alice, "To": bob,
		"Subject": "Reset your password"}, Body: "please review"}
	r.check(r.smtpTo(forged.Format()))
	for _, m := range r.list(r.b, bob, domain.Junk, "") {
		e := r.get(r.b, bob, m.ID)
		fmt.Printf("junk: %-24q because: %s\n", e.Subject, e.Verdict)
	}
	_, err := r.a.Mail.Send(domain.Draft{From: alice, To: []string{bob}, Subject: "invoice",
		Attachments: []domain.Attachment{{Name: "invoice.exe", Data: []byte("MZ...." + filter.FakeVirus)}}})
	fmt.Println("outgoing infected file:", err)
	sent := 0
	for ; sent < 100; sent++ {
		if _, err = r.a.Mail.Send(domain.Draft{From: carol, To: []string{alice}, Subject: "spam run", Body: "hi"}); errors.Is(err, domain.ErrRateLimited) {
			break
		}
	}
	fmt.Printf("carol was stopped after %d rapid sends: %v\n", sent, err)
}

func (r *run) foldersAndThreads() {
	section("7. Folders, read/unread, conversation threads")
	inbox := r.list(r.b, bob, domain.Inbox, "")
	fmt.Println("bob unread:", len(r.list(r.b, bob, domain.Inbox, "unread")), subjects(inbox))
	report := r.get(r.b, bob, inbox[len(inbox)-1].ID) // oldest
	_, err := r.b.Mail.SetRead(bob, report.ID, true)
	r.check(err)
	fmt.Println("after reading the report, unread:", len(r.list(r.b, bob, domain.Inbox, "unread")),
		"read:", subjects(r.list(r.b, bob, domain.Inbox, "read")))
	reply := r.send(r.b, domain.Draft{From: bob, To: []string{alice}, Subject: "Re: Quarterly report",
		Body: "thanks, can you review page two", InReplyTo: report.MessageID})
	r.Settle()
	r.send(r.a, domain.Draft{From: alice, To: []string{bob}, Subject: "Re: Quarterly report", Body: "done", InReplyTo: reply.MessageID})
	r.Settle()
	thread, err := r.b.Mail.Thread(bob, report.ThreadID)
	r.check(err)
	fmt.Println("bob's conversation view:")
	for _, e := range thread {
		fmt.Printf("    %-6s %-18s %s\n", e.Folder, e.From, e.Subject)
	}
}

func (r *run) dedup() {
	section("8. Attachment de-duplication (content-addressed blob store)")
	r.send(r.b, domain.Draft{From: bob, To: []string{dan}, Subject: "fwd report", Body: "see attached",
		Attachments: []domain.Attachment{{Name: "copy.csv", Data: r.report}}})
	logical, physical := r.b.Blobs.Stats()
	fmt.Printf("beta stored %d attachment bytes physically for %d logical bytes\n", physical, logical)
}

func (r *run) search() {
	section("9. Search: per-user inverted index on an LSM tree, updated asynchronously")
	r.b.Mail.Search.SetLag(100 * time.Millisecond)
	r.send(r.a, domain.Draft{From: alice, To: []string{dan}, Subject: "Zebra plan", Body: "the zebra launches friday"})
	for r.a.Queue.Depth() > 0 {
		time.Sleep(time.Millisecond)
	}
	now, err := r.b.Mail.Find(dan, "zebra")
	r.check(err)
	r.b.Mail.Search.WaitIdle()
	later, err := r.b.Mail.Find(dan, "zebra")
	r.check(err)
	fmt.Printf("dan searches 'zebra' right after delivery: %d hits; once indexed: %d hit\n", len(now), len(later))
	r.b.Mail.Search.SetLag(0)
	// The last query returns nothing: that mail belongs to dan, not bob.
	for _, q := range []string{"report", "from:alice subject:report", "report is:unread", "report in:sent", "zebra"} {
		res, err := r.b.Mail.Find(bob, q)
		r.check(err)
		fmt.Printf("    bob: %-28q -> %s\n", q, subjects(res))
	}
	scan := &repository.ScanSearch{Mail: r.b.Store}
	before := r.b.Index.Examined.Load()
	a, err := r.b.Index.Lookup(bob, []string{"subject:report"})
	r.check(err)
	b, err := scan.Lookup(bob, []string{"subject:report"})
	r.check(err)
	fmt.Printf("subject:report, two SearchRepository implementations: inverted index read %d entries, mailbox scan read %d emails (hits %d/%d)\n",
		r.b.Index.Examined.Load()-before, scan.Examined.Load(), len(a), len(b))
}

func (r *run) failover() {
	section("10. Metadata partitioned by user; leader dies (consistency over availability)")
	for _, u := range []string{bob, dan} {
		i, _ := r.b.Store.PartitionOf(u)
		fmt.Printf("    %s lives on partition %d\n", u, i)
	}
	_, p := r.b.Store.PartitionOf(bob)
	count := len(r.list(r.b, bob, domain.Inbox, ""))
	p.KillLeader()
	_, err := r.b.Mail.Page(bob, domain.Inbox, "", "", 0)
	fmt.Println("leader down, read:", err)
	r.a.Mail.OnAttempt = func(_ domain.Outbound, attempt int, err error) {
		if attempt == 1 {
			fmt.Println("    incoming mail for bob is refused temporarily:", err)
		}
	}
	r.send(r.a, domain.Draft{From: alice, To: []string{bob}, Subject: "during the outage", Body: "notes on the project"})
	time.Sleep(200 * time.Millisecond)
	r.check(p.Failover())
	r.Settle()
	r.a.Mail.OnAttempt = nil
	fmt.Printf("after failover: inbox had %d, now %d (nothing lost, the queued mail arrived)\n", count, len(r.list(r.b, bob, domain.Inbox, "")))
}

func (r *run) longPoll() {
	section("11. Offline client catches up with a long poll")
	resp, err := http.Get("http://" + r.base + "/v1/events?user=" + dan + "&after=0")
	if err != nil {
		r.check(err)
		return
	}
	defer resp.Body.Close()
	var events []domain.Event
	r.check(json.NewDecoder(resp.Body).Decode(&events))
	for _, e := range events {
		fmt.Printf("    seq %d %s %q\n", e.Seq, e.From, e.Subject)
	}
}

func (r *run) restart() {
	section("12. Queued mail survives a restart (journal replay)")
	path := filepath.Join(r.Dir, "restart.journal")
	q, err := queue.Open[domain.Outbound](path, r.Policy)
	if err != nil {
		r.check(err)
		return
	}
	for i := range 3 {
		r.check(q.Enqueue(fmt.Sprint(i), domain.Outbound{To: []string{bob}}))
	}
	q.Close() // no workers ran: the process "died" with mail still queued
	if q, err = queue.Open[domain.Outbound](path, r.Policy); err != nil {
		r.check(err)
		return
	}
	fmt.Println("jobs enqueued before the crash: 3, pending after reopening:", q.Depth())
	q.Close()
}

func (r *run) storage() {
	section("13. Inside the LSM tree: flushes, compaction, bloom filters")
	for _, disable := range []bool{true, false} {
		db, err := lsm.Open(filepath.Join(r.Dir, fmt.Sprint("lsm", disable)), 500)
		if err != nil {
			r.check(err)
			return
		}
		db.DisableBloom = disable
		for i := range 4000 {
			r.check(db.Write(lsm.KV{K: fmt.Sprintf("user%05d", i*7919%4000*2), V: []byte("v")}))
		}
		for i := range 2000 {
			db.Get(fmt.Sprintf("user%05d", i*2+1)) // keys that do not exist
		}
		s := db.Stats()
		fmt.Printf("    bloom=%-5v flushes=%d compactions=%d files=%d  2000 misses -> %4d file lookups, %4d skipped\n",
			!disable, s.Flushes, s.Compactions, s.Files, s.TableReads, s.BloomSkips)
		db.Close()
	}
}
