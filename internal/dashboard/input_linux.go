//go:build linux

package dashboard

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func readCommand(
	input *os.File,
	pending *[]byte,
	timeout time.Duration,
) (quit, eof bool, err error) {
	fd := int(input.Fd())

	var fds syscall.FdSet

	wordBits := int(unsafe.Sizeof(fds.Bits[0])) * 8

	if fd < 0 || fd/wordBits >= len(fds.Bits) {
		return false, false, fmt.Errorf(
			"input fd %d exceeds select range",
			fd,
		)
	}

	fds.Bits[fd/wordBits] |= 1 << uint(fd%wordBits)

	tv := syscall.NsecToTimeval(
		timeout.Nanoseconds(),
	)

	ready, err := syscall.Select(
		fd+1,
		&fds,
		nil,
		nil,
		&tv,
	)

	if errors.Is(err, syscall.EINTR) {
		return false, false, nil
	}

	if err != nil {
		return false, false, fmt.Errorf(
			"poll dashboard input: %w",
			err,
		)
	}

	if ready == 0 {
		return false, false, nil
	}

	var chunk [512]byte

	n, err := syscall.Read(fd, chunk[:])

	if errors.Is(err, syscall.EINTR) ||
		errors.Is(err, syscall.EAGAIN) {
		return false, false, nil
	}

	if err != nil {
		return false, false, fmt.Errorf(
			"read dashboard input: %w",
			err,
		)
	}

	if n == 0 {
		return false, true, nil
	}

	for _, c := range chunk[:n] {
		if c == '\n' || c == '\r' {
			cmd := strings.ToLower(
				strings.TrimSpace(string(*pending)),
			)

			*pending = (*pending)[:0]

			if cmd == "q" || cmd == "quit" {
				return true, false, nil
			}

			continue
		}

		if len(*pending) >= 4096 {
			return false, false, fmt.Errorf(
				"dashboard input line too long",
			)
		}

		*pending = append(*pending, c)
	}

	return false, false, nil
}
