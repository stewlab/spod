// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"errors"
	"fmt"
	"strings"
)

// ErrUnprivilegedUserns reports that the kernel refused to unshare the user
// and other namespaces a container start needs. Ubuntu 23.10 and later
// restrict unprivileged user namespaces with AppArmor, so starting a
// container fails with EPERM from libcontainer's nsexec stage.
var ErrUnprivilegedUserns = errors.New("unprivileged user namespaces are blocked")

// wrapStartErr annotates a failed container start with ErrUnprivilegedUserns
// when the kernel blocked the namespace creations. libcontainer forwards the
// nsexec log through a pipe, so the errno arrives as text rather than as a
// Go error, and the classification reads that text: "failed to unshare" is
// nsexec's try_unshare bail message, which retries EINVAL and only reports
// harder failures, and pairing it with EPERM is the signature of the AppArmor
// restriction rather than of ordinary misconfiguration.
func wrapStartErr(err error) error {
	msg := err.Error()
	if !strings.Contains(msg, "failed to unshare") || !strings.Contains(strings.ToLower(msg), "operation not permitted") {
		return err
	}
	return fmt.Errorf("%w: %w (AppArmor restriction on Ubuntu 23.10 and later; load an AppArmor profile granting \"userns,\" to the engine binary, or run: sudo sysctl -w kernel.apparmor_restrict_unprivileged_userns=0)", ErrUnprivilegedUserns, err)
}
