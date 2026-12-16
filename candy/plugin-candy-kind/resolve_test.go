package candykind

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/opencharly/sdk/storekit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// headerJSON is the call header the host sends: the registry key of the word the call serves.
func headerJSON(t *testing.T, key string) []byte {
	t.Helper()
	out, err := json.Marshal(map[string]string{"call_id": "c1", "key": key})
	if err != nil {
		t.Fatalf("marshal header: %v", err)
	}
	return out
}

// nodeJSON is the `#NodeInput` the host sends on the resolve row: the pre-decoded canonical
// box⊻layer node as the body.
func nodeJSON(t *testing.T, body map[string]any) []byte {
	t.Helper()
	out, err := json.Marshal(spec.NodeInput{Identity: "kind:candy", Body: body})
	if err != nil {
		t.Fatalf("marshal node: %v", err)
	}
	return out
}

// TestResolveEchoesTheBody pins the candy kind's resolve row (opencharly/spec#322): the value is
// the node's body carried as OPAQUE BYTES, echoed verbatim, and the digest is the sha256
// content address of exactly those bytes.
func TestResolveEchoesTheBody(t *testing.T) {
	body := map[string]any{"name": "demo", "kind": "candy"}
	out, err := server{NewMeta()}.Resolve(context.Background(), &pb.ResolveInput{
		Resolve:    nodeJSON(t, body),
		HeaderJson: headerJSON(t, "kind:candy"),
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	var reply spec.ResolveOutput
	if err := json.Unmarshal(out.GetResolve(), &reply); err != nil {
		t.Fatalf("decode reply: %v", err)
	}
	valueBytes, err := json.Marshal(reply.Value)
	if err != nil {
		t.Fatalf("marshal value: %v", err)
	}
	var echoed map[string]any
	if err := json.Unmarshal(valueBytes, &echoed); err != nil {
		t.Fatalf("decode echoed value: %v", err)
	}
	if echoed["name"] != "demo" || echoed["kind"] != "candy" {
		t.Errorf("echoed value = %v, want the body verbatim", echoed)
	}
	wantDigest, err := storekit.DigestOf(valueBytes)
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	if string(reply.Digest) != wantDigest {
		t.Errorf("digest = %q, want the sha256 of the value bytes %q", reply.Digest, wantDigest)
	}
}

// TestResolveRejectsEmptyBody pins the guard the opaque carrier needs: a node with no body is
// not "an empty node", it is a host bug, and the row must say so rather than echo null.
func TestResolveRejectsEmptyBody(t *testing.T) {
	_, err := server{NewMeta()}.Resolve(context.Background(), &pb.ResolveInput{
		Resolve:    []byte(`{"identity":"kind:candy"}`),
		HeaderJson: headerJSON(t, "kind:candy"),
	})
	if err == nil {
		t.Fatal("a node with no body was accepted; the guard is gone")
	}
}

// TestResolveRejectsAnotherWord proves the row serves only kind:candy: a call for another
// role or word is refused rather than answered.
func TestResolveRejectsAnotherWord(t *testing.T) {
	for _, key := range []string{"verb:candy", "kind:substrate", ""} {
		_, err := server{NewMeta()}.Resolve(context.Background(), &pb.ResolveInput{
			Resolve:    nodeJSON(t, map[string]any{"name": "demo"}),
			HeaderJson: headerJSON(t, key),
		})
		if err == nil {
			t.Errorf("key %q was accepted, want a refusal", key)
		}
	}
}
