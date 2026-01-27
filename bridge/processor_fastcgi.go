package bridge

import (
	"bytes"
	"context"
	"fmt"
	"io"

	fcgiclient "github.com/tomasen/fcgi_client"
)

func NewFastCGIProcessor(net, addr, script string, log logger) Processor {
	return func(ctx context.Context, env map[string]string, body []byte) error {
		conn, err := fcgiclient.Dial(net, addr)
		if err != nil {
			log.Errorf("Unable to connect to FastCGI server: %v", err)
			return ErrProcessorInternal
		}
		defer conn.Close()

		if env == nil {
			env = map[string]string{}
		}

		if _, ok := env["REQUEST_METHOD"]; !ok {
			env["REQUEST_METHOD"] = "POST"
		}

		if _, ok := env["REQUEST_URI"]; !ok {
			env["REQUEST_URI"] = "/"
		}

		env["CONTENT_LENGTH"] = fmt.Sprint(len(body))
		env["SCRIPT_FILENAME"] = script

		// Debug: log all env vars being sent to FastCGI
		log.Debugf("FastCGI request env vars:")
		for k, v := range env {
			log.Debugf("  %s: %q", k, v)
		}

		resp, err := conn.Request(env, bytes.NewReader(append(body, 13, 10, 13, 10)))
		if err != nil {
			log.Errorf("An error occurred while making FastCGI request: %v", err)
			return ErrProcessorInternal
		}

		log.Debugf("FastCGI response status: %d", resp.StatusCode)

		// Read and log response body before closing connection
		if resp.Body != nil {
			bodyBytes, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil {
				log.Errorf("Failed to read response body: %v", err)
			} else {
				log.Debugf("Response body: %s", string(bodyBytes))
			}
		}

		c := resp.StatusCode / 100
		if c == 0 {
			return ErrUnknownStatus
		}

		if c == 2 {
			return nil
		}

		if c == 3 || c == 4 {
			return ErrProcessingError
		}

		return ErrProcessingFailed
	}
}
