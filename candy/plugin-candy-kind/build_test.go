package candykind

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"go.yaml.in/yaml/v4"
	"google.golang.org/grpc"
)

// fakeHost answers the one host row the Build row uses: the `call` row relaying an api request.
// The embedded nil pb.CharlyClient satisfies the rest of the generated interface; a call to any
// other row panics on the nil interface, which the tests read as "the row was reached".
type fakeHost struct {
	pb.CharlyClient
	calls   []*pb.CallInput
	reply   []byte
	errJSON []byte
	err     error
}

func (f *fakeHost) Call(_ context.Context, in *pb.CallInput, _ ...grpc.CallOption) (*pb.CallOutput, error) {
	f.calls = append(f.calls, in)
	if f.err != nil {
		return nil, f.err
	}
	return &pb.CallOutput{Call: f.reply, ErrorJson: f.errJSON}, nil
}

const testDigest = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

// buildInputJSON is a valid #BuildInput: one ordered env action, the image form.
func buildInputJSON(t *testing.T) []byte {
	t.Helper()
	return []byte(`{"identity":"demo","start":{"form":"image","digest":"` + testDigest + `"},"ir":[{"env":{"name":"FOO","value":"bar"}}],"form":"image"}`)
}

// producerReply is the api reply body of a successful build: #BuildOutput with one artifact.
func producerReply(t *testing.T, artifact string) []byte {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"reply": map[string]any{"artifact": map[string]string{"form": "image", "digest": artifact}},
	})
	if err != nil {
		t.Fatalf("marshal producer reply: %v", err)
	}
	return body
}

// TestBuildRelaysToTheProducer pins the Build row: the same #BuildInput travels to the one build
// producer through the core-relayed api, carrying the served call's call_id in the relayed
// header (D-PROTO-12), and the producer's #BuildOutput is returned.
func TestBuildRelaysToTheProducer(t *testing.T) {
	artifact := "sha256:" + strings.Repeat("b", 64)
	host := &fakeHost{reply: producerReply(t, artifact)}
	ctx := sdk.ContextWithExecutor(context.Background(), sdk.NewInProcExecutor(host, ""))
	out, err := server{NewMeta()}.Build(ctx, &pb.BuildInput{
		Build:      buildInputJSON(t),
		HeaderJson: headerJSON(t, "kind:candy"),
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(host.calls) != 1 {
		t.Fatalf("host call count = %d, want 1", len(host.calls))
	}
	call := host.calls[0]
	var hdr struct {
		CallID string `json:"call_id"`
		Key    string `json:"key"`
	}
	if err := json.Unmarshal(call.GetHeaderJson(), &hdr); err != nil {
		t.Fatalf("decode relayed header: %v", err)
	}
	if hdr.Key != buildAPIKey {
		t.Errorf("relayed header key = %q, want %q", hdr.Key, buildAPIKey)
	}
	if hdr.CallID != "c1" {
		t.Errorf("relayed call_id = %q, want the served call's c1 (D-PROTO-12)", hdr.CallID)
	}
	var sent sdk.CallInput
	if err := json.Unmarshal(call.GetCall(), &sent); err != nil {
		t.Fatalf("decode relayed payload: %v", err)
	}
	sentInput, err := json.Marshal(sent.Request)
	if err != nil {
		t.Fatalf("marshal relayed request: %v", err)
	}
	var want, got map[string]any
	if err := json.Unmarshal(buildInputJSON(t), &want); err != nil {
		t.Fatalf("decode want: %v", err)
	}
	if err := json.Unmarshal(sentInput, &got); err != nil {
		t.Fatalf("decode got: %v", err)
	}
	if got["identity"] != want["identity"] || got["form"] != want["form"] {
		t.Errorf("relayed #BuildInput = %v, want %v", got, want)
	}
	var reply struct {
		Artifact struct {
			Form   string `json:"form"`
			Digest string `json:"digest"`
		} `json:"artifact"`
	}
	if err := json.Unmarshal(out.GetBuild(), &reply); err != nil {
		t.Fatalf("decode reply: %v", err)
	}
	if reply.Artifact.Form != "image" || reply.Artifact.Digest != artifact {
		t.Errorf("artifact = %+v, want image %s", reply.Artifact, artifact)
	}
}

// TestBuildRefusesAnotherWord proves the row answers only the candy word, before any host call.
func TestBuildRefusesAnotherWord(t *testing.T) {
	host := &fakeHost{reply: producerReply(t, testDigest)}
	ctx := sdk.ContextWithExecutor(context.Background(), sdk.NewInProcExecutor(host, ""))
	_, err := server{NewMeta()}.Build(ctx, &pb.BuildInput{
		Build:      buildInputJSON(t),
		HeaderJson: headerJSON(t, "kind:pod"),
	})
	if err == nil {
		t.Fatal("Build accepted a call for another word")
	}
	if len(host.calls) != 0 {
		t.Errorf("host was called %d times for a refused word", len(host.calls))
	}
}

// TestBuildRefusesMalformedInput proves an invalid #BuildInput is refused before the producer is
// reached (D-PROTO-6: a message that does not validate is answered invalid, never coerced).
func TestBuildRefusesMalformedInput(t *testing.T) {
	host := &fakeHost{reply: producerReply(t, testDigest)}
	ctx := sdk.ContextWithExecutor(context.Background(), sdk.NewInProcExecutor(host, ""))
	_, err := server{NewMeta()}.Build(ctx, &pb.BuildInput{
		Build:      []byte(`{"identity":"demo"}`),
		HeaderJson: headerJSON(t, "kind:candy"),
	})
	if err == nil {
		t.Fatal("Build accepted an incomplete #BuildInput")
	}
	if len(host.calls) != 0 {
		t.Errorf("producer was called %d times for a malformed input", len(host.calls))
	}
}

// TestBuildPropagatesProducerError proves a failed producer returns no artifact: the row fails
// with the producer's error.
func TestBuildPropagatesProducerError(t *testing.T) {
	host := &fakeHost{errJSON: []byte(`{"code":"unavailable","message":"producer down"}`)}
	ctx := sdk.ContextWithExecutor(context.Background(), sdk.NewInProcExecutor(host, ""))
	out, err := server{NewMeta()}.Build(ctx, &pb.BuildInput{
		Build:      buildInputJSON(t),
		HeaderJson: headerJSON(t, "kind:candy"),
	})
	if err == nil {
		t.Fatalf("Build succeeded despite the producer error: %v", out)
	}
	if !strings.Contains(err.Error(), "producer down") {
		t.Errorf("error = %v, want the producer's message", err)
	}
	if len(out.GetBuild()) != 0 {
		t.Errorf("a failed build returned an artifact: %s", out.GetBuild())
	}
}

// TestBuildNeedsHostService proves a failed relay is a loud error, not an empty answer.
func TestBuildNeedsHostService(t *testing.T) {
	t.Setenv("CHARLY_HOST_SOCKET", "")
	_, err := server{NewMeta()}.Build(context.Background(), &pb.BuildInput{
		Build:      buildInputJSON(t),
		HeaderJson: headerJSON(t, "kind:candy"),
	})
	if err == nil {
		t.Fatal("Build succeeded with no host service")
	}
	if !strings.Contains(err.Error(), "host service") {
		t.Errorf("error = %v, want the host service named", err)
	}
}

// TestCandyManifestUsesTheBuildProducerAPI pins the precondition D-CAP-5 and D-ROLE-7 put on the
// relay: the plugin candy lists the api it calls under `use:` (not `need:` — the candy kind loads
// in every project, and a missing build producer must answer `unmet` at the Build call, never
// fail the load; D-API-2). Without the declaration core answers `denied` and the relay is dead.
func TestCandyManifestUsesTheBuildProducerAPI(t *testing.T) {
	raw, err := os.ReadFile("charly.yml")
	if err != nil {
		t.Fatalf("read the candy manifest: %v", err)
	}
	var doc map[string]struct {
		Candy struct {
			Use map[string]map[string]any `yaml:"use"`
		} `yaml:"candy"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode the manifest: %v", err)
	}
	entry, ok := doc["plugin-candy-kind"]
	if !ok {
		t.Fatal("the manifest declares no plugin-candy-kind entity")
	}
	if _, ok := entry.Candy.Use["api"]["native_image_build"]; !ok {
		t.Errorf("the candy does not list api native_image_build under use: (got %v); core answers denied without it (D-CAP-5, D-ROLE-7)", entry.Candy.Use)
	}
}
