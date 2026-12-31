package tailnative

import "testing"

func TestMobileFrame(t *testing.T) {
	a := New("test", 320, 480)
	data := &struct{ Label string }{}
	a.data = data
	a.tpl = "<span>{{.Label}}</span>"
	a.On("change", func(e Event) {
		data.Label = e.Value
		a.Dispatch(func() { data.Label += "!"; a.Dispatch(func() { data.Label += "?" }) })
	})
	root, err := a.mobileFrame(Event{Name: "change", Value: "海图🗺"}, false)
	if err != nil || root.Text != "海图🗺!" {
		t.Fatalf("first frame: %+v %v", root, err)
	}
	root, err = a.mobileFrame(Event{}, true)
	if err != nil || root.Text != "海图🗺!?" {
		t.Fatalf("second frame: %+v %v", root, err)
	}
	a.tpl = ""
	if _, err := a.mobileFrame(Event{}, false); err == nil {
		t.Fatal("accepted empty template")
	}
}
