package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/DarthSim/overmind/v2/utils"

	"github.com/urfave/cli"
)

type cmdGetProcessInfoHandler struct {
	dialer
	JSON bool
}

func (h *cmdGetProcessInfoHandler) Run(c *cli.Context) error {
	conn, err := h.Dial()
	utils.FatalOnErr(err)

	cmd := "get-process-info"
	if h.JSON {
		cmd = "get-process-info-json"
	}

	if c.Args().Present() {
		fmt.Fprintf(conn, "%s %s\n", cmd, strings.Join(c.Args(), " "))
	} else {
		fmt.Fprintln(conn, cmd)
	}

	utils.ScanLines(conn, func(b []byte) bool {
		fmt.Fprintf(os.Stdout, "%s\n", b)
		return true
	})

	return nil
}
