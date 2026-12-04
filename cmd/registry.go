package cmd

import (
	"fmt"
	"log"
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
				Handler:           registryAccessLog(handler, log.New(cmd.ErrOrStderr(), "", log.LstdFlags|log.LUTC)),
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
	var seedDir string
	seed := &cobra.Command{
		Use: "seed [package...]", Short: "Publish all or selected starter packages locally",
		Long: "Publish the default starter catalog, or name packages individually. " +
			"The larger boost, openssl, libcurl, and sdl packages are opt-in.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return deps.Seed(cmd.Context(), seedDir, args, cmd.OutOrStdout(), cmd.ErrOrStderr())
		},
	}
	seed.Flags().StringVar(&seedDir, "dir", "./packages", "directory of versioned packages")
	group.AddCommand(cmd, seed)
	rootCmd.AddCommand(group)
}

func registryAccessLog(handler http.Handler, logger *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		response := &registryResponse{ResponseWriter: w, status: http.StatusOK}
		handler.ServeHTTP(response, r)
		logger.Printf("registry %s %q status=%d bytes=%d duration=%s",
			r.Method, r.URL.EscapedPath(), response.status, response.bytes,
			time.Since(start).Round(time.Microsecond))
	})
}

type registryResponse struct {
	http.ResponseWriter
	status int
	bytes  int
	wrote  bool
}

func (w *registryResponse) WriteHeader(status int) {
	if w.wrote {
		return
	}
	w.status, w.wrote = status, true
	w.ResponseWriter.WriteHeader(status)
}

func (w *registryResponse) Write(body []byte) (int, error) {
	if !w.wrote {
		// Let net/http write the implicit header and detect the content type.
		w.wrote = true
	}
	n, err := w.ResponseWriter.Write(body)
	w.bytes += n
	return n, err
}
