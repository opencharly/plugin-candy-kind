package candykind

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/transport"
)

type descriptorRelayHost struct {
	pb.UnimplementedCharlyServer
	received atomic.Int32
}

func (h *descriptorRelayHost) Call(_ context.Context, in *pb.CallInput) (*pb.CallOutput, error) {
	var header struct {
		CallID string `json:"call_id"`
		Key    string `json:"key"`
	}
	if err := json.Unmarshal(in.GetHeaderJson(), &header); err != nil {
		return nil, err
	}
	n := h.received.Add(1)
	if n > 2 || header.Key != buildAPIKey || header.CallID != fmt.Sprintf("c%d", n) {
		return nil, fmt.Errorf("unexpected relay %d: %+v", n, header)
	}
	var call sdk.CallInput
	if err := json.Unmarshal(in.GetCall(), &call); err != nil {
		return nil, err
	}
	request, err := json.Marshal(call.Request)
	if err != nil {
		return nil, err
	}
	var plan struct {
		Identity string
		Form     string
		IR       []map[string]map[string]string
	}
	if err := json.Unmarshal(request, &plan); err != nil {
		return nil, err
	}
	if plan.Identity != "demo" || plan.Form != "image" || len(plan.IR) != 1 || plan.IR[0]["env"]["value"] != "bar" {
		return nil, fmt.Errorf("unexpected build input: %s", request)
	}
	digest := "sha256:" + strings.Repeat(string(rune('a'+n)), 64)
	return &pb.CallOutput{Call: []byte(fmt.Sprintf(`{"reply":{"artifact":{"form":"image","digest":%q}}}`, digest))}, nil
}

func TestCandyBuildDescriptorChild(t *testing.T) {
	switch os.Args[len(os.Args)-1] {
	case "serve-relay":
		h := &descriptorRelayHost{}
		transport.Serve(h)
		if n := h.received.Load(); n != 2 {
			t.Fatalf("host calls=%d, want 2", n)
		}
	case "run-candy":
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		candy := server{NewMeta()}
		for i := 1; i <= 2; i++ {
			if i == 2 {
				if _, err := candy.Build(ctx, &pb.BuildInput{Build: []byte(`{"identity":"demo"}`), HeaderJson: headerJSON(t, "kind:candy")}); err == nil {
					t.Fatal("malformed request was accepted")
				}
			}
			header := strings.Replace(string(headerJSON(t, "kind:candy")), "c1", fmt.Sprintf("c%d", i), 1)
			out, err := candy.Build(ctx, &pb.BuildInput{Build: buildInputJSON(t), HeaderJson: []byte(header)})
			if err != nil {
				t.Fatal(err)
			}
			want := "sha256:" + strings.Repeat(string(rune('a'+i)), 64)
			if !strings.Contains(string(out.GetBuild()), want) {
				t.Fatalf("reply %s lacks %s", out.GetBuild(), want)
			}
		}
	}
}

func TestCandyBuildTwoCallsOneInheritedConnection(t *testing.T) {
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	host, candy := os.NewFile(uintptr(pair[0]), "host"), os.NewFile(uintptr(pair[1]), "candy")
	t.Cleanup(func() { _ = host.Close(); _ = candy.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	start := func(mode, env string, file *os.File) (*exec.Cmd, *strings.Builder) {
		t.Helper()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCandyBuildDescriptorChild$", "--", mode)
		cmd.Dir = t.TempDir()
		cmd.Env = []string{env + "=3"}
		cmd.ExtraFiles = []*os.File{file}
		logs := &strings.Builder{}
		cmd.Stdout, cmd.Stderr = logs, logs
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		_ = file.Close()
		return cmd, logs
	}
	hostCmd, hostLogs := start("serve-relay", transport.PluginSocketEnv, host)
	candyCmd, candyLogs := start("run-candy", transport.HostSocketEnv, candy)
	candyErr := candyCmd.Wait()
	hostErr := hostCmd.Wait()
	if candyErr != nil || hostErr != nil {
		t.Fatalf("candy: %v %s\nrelay: %v %s", candyErr, candyLogs, hostErr, hostLogs)
	}
}
