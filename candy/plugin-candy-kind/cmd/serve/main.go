// Command serve is the OUT-OF-PROCESS entrypoint for the candy box⊻layer factory kind plugin: a
// thin shim serving the importable CharlyServer over go-plugin gRPC (the SAME server compiles INTO
// charly in-process via plugins_generated.go).
package main

import (
	candykind "github.com/opencharly/plugin-candy-kind/candy/plugin-candy-kind"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(candykind.NewServer(), candykind.CLIMain) }
