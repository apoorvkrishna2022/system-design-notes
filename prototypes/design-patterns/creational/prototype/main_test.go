package main

import (
	"reflect"
	"sync"
	"testing"
)

func TestClonesAreIndependent(t *testing.T) {
	reg := NewTemplates()
	src := base()
	reg.Register("k", src)
	customise(src) // mutating the source after Register must not matter
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			c, err := reg.New("k")
			if err != nil {
				t.Error(err)
				return
			}
			customise(c)
		})
	}
	wg.Wait()
	got, _ := reg.New("k")
	if !reflect.DeepEqual(got, base()) {
		t.Fatalf("template changed: %+v", got)
	}
}

// Fails when someone adds a map/slice/pointer field and forgets Clone.
func TestCloneCoversEveryReferenceField(t *testing.T) {
	a := base()
	b := a.Clone()
	va, vb := reflect.ValueOf(*a), reflect.ValueOf(*b)
	for i := range va.NumField() {
		switch va.Field(i).Kind() {
		case reflect.Map, reflect.Slice, reflect.Pointer:
			if va.Field(i).Pointer() == vb.Field(i).Pointer() {
				t.Errorf("field %s is shared", va.Type().Field(i).Name)
			}
		}
	}
}
