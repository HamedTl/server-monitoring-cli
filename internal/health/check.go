package health

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func ValidateHTTP(target string) error {
	u, err := url.Parse(target)

	if err != nil ||
		u.Host == "" ||
		(u.Scheme != "http" &&
			u.Scheme != "https") {
		return fmt.Errorf(
			"--url must be an absolute http:// or https:// URL",
		)
	}

	return nil
}

func ValidateTCP(target string) error {
	host, port, err := net.SplitHostPort(target)

	if err != nil || host == "" {
		return fmt.Errorf(
			"--tcp must be host:port",
		)
	}

	n, err := strconv.Atoi(port)

	if err != nil || n < 1 || n > 65535 {
		return fmt.Errorf(
			"--tcp port must be 1..65535",
		)
	}

	return nil
}

func HTTP(
	ctx context.Context,
	target string,
	timeout time.Duration,
) (model.CheckResult, error) {
	result := model.CheckResult{
		Type:   "http",
		Target: target,
	}

	if timeout <= 0 {
		return result, fmt.Errorf(
			"timeout must be positive",
		)
	}

	if err := ValidateHTTP(target); err != nil {
		return result, err
	}

	client := &http.Client{
		Timeout: timeout,
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		target,
		nil,
	)
	if err != nil {
		return result, err
	}

	start := time.Now()

	response, err := client.Do(request)

	result.LatencyMS =
		float64(time.Since(start).Microseconds()) / 1000

	if err != nil {
		result.Error = err.Error()
		return result, nil
	}

	defer response.Body.Close()

	result.StatusCode = response.StatusCode

	result.OK =
		response.StatusCode >= 200 &&
			response.StatusCode < 400

	if !result.OK {
		result.Error = fmt.Sprintf(
			"HTTP %d",
			response.StatusCode,
		)
	}

	return result, nil
}

func TCP(
	ctx context.Context,
	target string,
	timeout time.Duration,
) (model.CheckResult, error) {
	result := model.CheckResult{
		Type:   "tcp",
		Target: target,
	}

	if timeout <= 0 {
		return result, fmt.Errorf(
			"timeout must be positive",
		)
	}

	if err := ValidateTCP(target); err != nil {
		return result, err
	}

	start := time.Now()

	dialer := &net.Dialer{
		Timeout: timeout,
	}

	conn, err := dialer.DialContext(
		ctx,
		"tcp",
		target,
	)

	result.LatencyMS =
		float64(time.Since(start).Microseconds()) / 1000

	if err != nil {
		result.Error = err.Error()
		return result, nil
	}

	conn.Close()

	result.OK = true

	return result, nil
}
