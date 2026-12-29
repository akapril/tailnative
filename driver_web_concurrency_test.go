//go:build tailnative_web

package tailnative

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestWebEventCanChangeTheWindow(t *testing.T) {
	a := New("start", 300, 200)
	a.tpl = "<div>ok</div>"
	wh := newWebHost(a)
	// Broadcast takes the same host lock as title and size changes.
	a.attachCallbacks(hostCallbacks{winTitle: func(string) { wh.broadcast() }})
	a.On("go", func(Event) { a.SetTitle("changed") })
	done := make(chan int, 1)
	go func() {
		w := httptest.NewRecorder()
		wh.handleEvent(w, httptest.NewRequest(http.MethodPost, "/_tn/event?name=go", nil))
		done <- w.Code
	}()
	select {
	case code := <-done:
		if code != 200 {
			t.Error(code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("event callback deadlocked with host notification")
	}
}

func TestWebDispatchSerializesWithRender(t *testing.T) {
	a := New("state", 300, 200)
	data := struct{ Count int }{}
	a.tpl = "<div>{{.Count}}</div>"
	a.data = &data
	wh := newWebHost(a)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			a.Dispatch(func() { data.Count++ })
			wh.processPending()
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			if _, err := wh.renderFragment(i%2 == 0); err != nil {
				t.Error(err)
			}
		}
	}()
	wg.Wait()
	if data.Count != 100 {
		t.Fatal(data.Count)
	}
}
