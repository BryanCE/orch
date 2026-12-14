package wire

import "testing"

func TestConforms(t *testing.T) {
	valid := []byte(`{"pid":1,"codeHash":"abc","entrypoint":"/orchd","startedAt":"2026-12-13T00:00:00.000Z"}`)
	if err := Conforms("LockRecord", valid); err != nil {
		t.Fatalf("valid lock record: %v", err)
	}
	missing := []byte(`{"pid":1,"codeHash":"abc","entrypoint":"/orchd"}`)
	if err := Conforms("LockRecord", missing); err == nil {
		t.Fatal("lock record without startedAt conforms")
	}
	if err := Conforms("NoSuchComponent", valid); err == nil {
		t.Fatal("unknown component name conforms")
	}
}
