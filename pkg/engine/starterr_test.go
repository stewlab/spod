// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"errors"
	"strings"
	"testing"
)

func TestWrapStartErr(t *testing.T) {
	blocked := errors.New("unable to start container process: can't get final child's PID from pipe: EOF; runc init error(s): nsexec-1[3514]: failed to unshare remaining namespaces: Operation not permitted; nsexec-0[3514]: failed to sync with stage-1: next state (got 0 of 4 bytes)")
	err := wrapStartErr(blocked)
	if !errors.Is(err, ErrUnprivilegedUserns) {
		t.Fatalf("expected ErrUnprivilegedUserns, got: %v", err)
	}
	if !errors.Is(err, blocked) {
		t.Fatalf("expected the original error to stay matchable, got: %v", err)
	}
	if !strings.Contains(err.Error(), "kernel.apparmor_restrict_unprivileged_userns") {
		t.Fatalf("expected the remediation in the error, got: %v", err)
	}

	userns := errors.New("runc init error(s): nsexec-1[3514]: failed to unshare user namespace: Operation not permitted")
	if !errors.Is(wrapStartErr(userns), ErrUnprivilegedUserns) {
		t.Fatalf("expected ErrUnprivilegedUserns, got: %v", userns)
	}

	other := errors.New("unable to start container process: can't get final child's PID from pipe: EOF")
	if errors.Is(wrapStartErr(other), ErrUnprivilegedUserns) {
		t.Fatalf("expected an unrelated start failure to pass through unclassified, got: %v", other)
	}

	invalid := errors.New("runc init error(s): nsexec-1[3514]: failed to unshare remaining namespaces: Invalid argument")
	if errors.Is(wrapStartErr(invalid), ErrUnprivilegedUserns) {
		t.Fatalf("expected a non-EPERM unshare failure to pass through unclassified, got: %v", invalid)
	}
}
