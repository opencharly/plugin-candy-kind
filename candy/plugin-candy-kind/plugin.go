// Package candykind is the importable form of charly's `kind:candy` — the `candy` box⊻layer
// factory KIND, served over the method table. It serves ONE word (`kind:candy`; Structural is
// FALSE — candy nests no deploy members, and the host folds it into its candy kind branch).
//
// PURE-ECHO seam (mirrors candy/plugin-substrate). A `candy:` value is RICH + core-referencing
// (#Candy/#Box with host-canonicalized shorthand), so it can neither ride a plugin_input nor be
// validated by a self-contained plugin schema. The HOST pre-decodes the CANONICAL box⊻layer node
// via the BOOTSTRAP-CRITICAL core candyIsImage + buildCandy (the SINGLE decode source that STAYS
// core — the discovered-candy pre-check in unified.go calls it DIRECTLY), validates the value
// against the KEPT #CandyValue def, and sends the node as the `resolve` row's `body`. This
// `resolve` row echoes that body verbatim as OPAQUE BYTES, with the sha256 content address of
// exactly those bytes.
//
// Usable COMPILED-IN (NewServer via plugins_generated.go) OR served OUT-OF-PROCESS by the
// cmd/serve shim — one server, two placements.
//
// NOTE the sibling candy/plugin-candy is a DIFFERENT plugin (the `command:candy` CLI authoring
// surface); this one is `kind:candy`. Distinct classes, distinct dirs.
package candykind

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/storekit"
	"github.com/opencharly/spec/climodel"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
	"github.com/opencharly/spec/transport"
)

// buildAPIKey is the api key of the one build producer (plugin-build), served on the `call`
// row (D-API-1, D-ROLE-7): the producer receives the same #BuildInput and answers #BuildOutput.
const buildAPIKey = "api:native_image_build"

//go:embed schema/*.cue
var schemaFS embed.FS

// NewMeta returns the shared describe half of this plugin's CharlyServer: its kind capability
// (Class "kind", word "candy") and the embedded CUE schema that documents the kind's surface.
// The rich box⊻layer value is validated HOST-SIDE against the kept #CandyValue core def, not by
// a plugin_input def served here, so no InputDef is declared.
func NewMeta() *sdk.Meta {
	return sdk.NewMeta(
		[]sdk.ProvidedCapability{{Class: "kind", Word: "candy"}},
		schemaFS)
}

// server serves the rows of the `kind` role this plugin provides. sdk.Meta answers `describe`
// (the capabilities this candy declares, the CUE source that documents its surface) and embeds
// pb.UnimplementedCharlyServer, so every row this plugin does not serve refuses loudly instead
// of panicking.
type server struct{ *sdk.Meta }

// NewServer is the plugin's CharlyServer: the one constructor a per-plugin cmd/serve passes to
// transport.Main, and the one a shared charly-lib registry names for this plugin.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// Resolve answers the `resolve` row for the `candy` word. The host sends the pre-decoded
// canonical box⊻layer node as the request's `body` (a full image through spec.Box, or a layer
// fragment through spec.Candy) plus the call header, whose `key` is the registry key
// `kind:candy` that names the word this call is for. The value is that node as OPAQUE BYTES,
// echoed verbatim; the digest is the sha256 content address of exactly those bytes.
func (server) Resolve(_ context.Context, in *pb.ResolveInput) (*pb.ResolveOutput, error) {
	if err := checkKey(in.GetHeaderJson()); err != nil {
		return nil, err
	}
	var node spec.NodeInput
	if len(in.GetResolve()) > 0 {
		if err := json.Unmarshal(in.GetResolve(), &node); err != nil {
			return nil, fmt.Errorf("candy kind: decode node: %w", err)
		}
	}
	raw, err := json.Marshal(node.Body)
	if err != nil {
		return nil, fmt.Errorf("candy kind: marshal body: %w", err)
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, fmt.Errorf("candy kind: the node carries no body")
	}
	var carried spec.Opaque
	if err := json.Unmarshal(raw, &carried); err != nil {
		return nil, fmt.Errorf("candy kind: decode resolved value: %w", err)
	}
	valueBytes, err := json.Marshal(carried)
	if err != nil {
		return nil, fmt.Errorf("candy kind: marshal resolved value: %w", err)
	}
	digest, err := storekit.DigestOf(valueBytes)
	if err != nil {
		return nil, fmt.Errorf("candy kind: digest resolved value: %w", err)
	}
	out, err := json.Marshal(spec.ResolveOutput{Value: carried, Digest: spec.Digest(digest)})
	if err != nil {
		return nil, fmt.Errorf("candy kind: marshal reply: %w", err)
	}
	return &pb.ResolveOutput{Resolve: out}, nil
}

// Build answers the `build` row for the `candy` word (DESIGN §14.3): core's stage driver sends
// the validated #BuildInput (identity, start, ir, form) plus the call header keyed `kind:candy`.
// The handler selects nothing and opens no store: it forwards the same #BuildInput to the one
// build producer through the core-relayed api (D-API-1, D-ROLE-7, D-PROTO-13) and returns the
// producer's #BuildOutput. Core's Build stage driver records the reachable store entry from the
// returned artifact digest before the receipt is used.
func (server) Build(ctx context.Context, in *pb.BuildInput) (*pb.BuildOutput, error) {
	if err := checkKey(in.GetHeaderJson()); err != nil {
		return nil, err
	}
	ctx = sdk.ContextWithCallHeader(ctx, in.GetHeaderJson())
	var input spec.BuildInput
	if err := climodel.DecodeGeneratedJSON("#BuildInput", in.GetBuild(), &input); err != nil {
		return nil, fmt.Errorf("candy kind: decode #BuildInput: %w", err)
	}
	ex, ok := sdk.ExecutorFromContext(ctx)
	if !ok {
		client, conn, err := transport.HostClient()
		if err != nil {
			return nil, fmt.Errorf("candy kind: the host service is unavailable for the build relay: %w", err)
		}
		defer func() { _ = conn.Close() }()
		ex = sdk.NewInProcExecutor(client, "")
	}
	call, err := sdk.NewCallInput(input)
	if err != nil {
		return nil, fmt.Errorf("candy kind: build request: %w", err)
	}
	reply, err := ex.Call(ctx, buildAPIKey, call)
	if err != nil {
		return nil, fmt.Errorf("candy kind: build producer %s: %w", buildAPIKey, err)
	}
	var out spec.BuildOutput
	if err := climodel.DecodeGeneratedJSON("#BuildOutput", reply, &out); err != nil {
		return nil, fmt.Errorf("candy kind: decode #BuildOutput: %w", err)
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return nil, fmt.Errorf("candy kind: marshal #BuildOutput: %w", err)
	}
	return &pb.BuildOutput{Build: raw}, nil
}

// checkKey reads the call header's registry key and refuses a call that names any word other
// than `kind:candy`. The header is JSON on the wire (`{call_id, key, deadline, grace}`); sdk
// keeps its own decoded copy unexported, so the plugin decodes the bytes it was sent.
func checkKey(headerJSON []byte) error {
	var h struct {
		Key string `json:"key"`
	}
	if len(headerJSON) > 0 {
		if err := json.Unmarshal(headerJSON, &h); err != nil {
			return fmt.Errorf("candy kind: decode call header: %w", err)
		}
	}
	role, word, ok := strings.Cut(h.Key, ":")
	if !ok || role != "kind" {
		return fmt.Errorf("candy kind: the call's key %q is not a kind key (<role>:<word>)", h.Key)
	}
	if word != "candy" {
		return fmt.Errorf("candy kind: the call names no word this plugin serves (header key %q)", h.Key)
	}
	return nil
}

// CLIMain is this plugin's command mode: a KIND serves rows over the method-table service and
// has no command of its own, so it refuses loudly rather than reporting success for work it
// never did.
func CLIMain(args []string) int {
	fmt.Fprintf(os.Stderr, "plugin-candy-kind: no command mode (asked with %v); a kind serves the `resolve` row\n", args)
	return 2
}
