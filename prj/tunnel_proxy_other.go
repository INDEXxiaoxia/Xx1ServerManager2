//go:build !windows

package main

import "errors"

var errProxyPlatform = errors.New("系统代理联动仅支持 Windows")

func claimUserProxy() (func(), error)           { return nil, errProxyPlatform }
func platformReadProxy() (proxySettings, error) { return proxySettings{}, errProxyPlatform }
func platformWriteProxy(proxySettings) error    { return errProxyPlatform }
