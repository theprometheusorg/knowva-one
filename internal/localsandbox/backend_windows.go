//go:build windows

package localsandbox

import (
	"github.com/theprometheusorg/knowva-one/internal/localsandbox/core"
	"github.com/theprometheusorg/knowva-one/internal/localsandbox/winhost"
)

func NewBackend() (core.Backend, error) { return winhost.New() }
