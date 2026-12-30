package notify

import "testing"

func TestPublishWakesAllSubscribers(t *testing.T) {
	h := NewHub()
	a, b, other := h.Subscribe("u"), h.Subscribe("u"), h.Subscribe("v")
	h.Publish("u")
	<-a
	<-b
	select {
	case <-other:
		t.Fatal("woke the wrong user")
	default:
	}
}
