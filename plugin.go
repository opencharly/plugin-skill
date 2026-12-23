// Package skill serves the kind `skill`: a skill, or an agent definition. `validate` holds a node to its
// file and to the other skills of the load (D-VAL-27, D-VAL-29).
//
// Core calls NewServer in its own process for the copy its binary carries, and cmd/serve starts the
// same server as a process of its own (D-CORE-4, D-PROTO-3).
package skill

import (
	"embed"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

//go:embed schema cue.mod
var schema embed.FS

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewKindServer("github.com/opencharly/plugin-skill", schema, "schema", map[string]sdk.KindRules{"skill": rules})
}
