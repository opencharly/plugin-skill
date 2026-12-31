// Command serve runs the plugin as a process of its own, on the descriptors core hands it.
package main

import (
	"github.com/opencharly/plugin-skill"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(skill.NewServer()) }
