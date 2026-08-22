package store

import "testing"

func TestFileRoundTrip(t *testing.T) {
	f := NewFile(t.TempDir() + "/nested/data.json")
	d := Snapshot{NextID: 2}
	if err := f.Save(d); err != nil {
		t.Fatal(err)
	}
	got, err := f.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.NextID != 2 {
		t.Fatalf("got %#v", got)
	}
}
