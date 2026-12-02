//go:build !js && !(windows && (amd64 || arm64))

package e2e

func cookieViewApp() {}

func webViewProcesses() []int { return nil }
