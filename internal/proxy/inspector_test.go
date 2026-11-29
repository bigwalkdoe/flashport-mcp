package proxy

import "testing"

func TestRingBufferAddAndList(t *testing.T) {
	rb := NewRingBuffer(3)
	for i := 0; i < 5; i++ {
		rb.Add(&CapturedRequest{RequestID: string(rune('a' + i)), ResponseStatus: 200})
	}
	// should keep last 3: c,d,e
	list := rb.List(10, false)
	if len(list) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(list))
	}
}
