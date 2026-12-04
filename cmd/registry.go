package cmd

import (
	"fmt"
	"net"
	"net/http"
	"time"

	"davidallendj/clide/internal/deps"
	"github.com/spf13/cobra"
)

func init() {
	var dir, listen string
	cmd := &cobra.Command{
		Use: "serve", Short: "Serve package ZIP archives over HTTP", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			handler, err := deps.Registry(dir)
			if err != nil {
				return err
			}
			listener, err := net.Listen("tcp", listen)
			if err != nil {
				return err
			}
			server := &http.Server{
				Handler:           handler,
				ReadHeaderTimeout: 5 * time.Second,
				ReadTimeout:       30 * time.Second,
				WriteTimeout:      60 * time.Second,
				IdleTimeout:       60 * time.Second,
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Serving registry at http://"+listener.Addr().String())
			return server.Serve(listener)
		},
	}
	cmd.Flags().StringVar(&dir, "dir", "./packages", "directory of versioned packages")
	cmd.Flags().StringVar(&listen, "listen", "127.0.0.1:8080", "TCP address to listen on")
	group := &cobra.Command{Use: "registry", Short: "Run a CLIDE package registry"}
	group.AddCommand(cmd)
	rootCmd.AddCommand(group)
}
