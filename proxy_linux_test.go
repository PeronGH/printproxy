package main

import (
	"reflect"
	"testing"
)

func TestParseGSettings(t *testing.T) {
	const servers = `org.gnome.system.proxy ignore-hosts ['localhost', '127.0.0.0/8', '::1']
org.gnome.system.proxy.http host '127.0.0.1'
org.gnome.system.proxy.http port 2088
org.gnome.system.proxy.https host ''
org.gnome.system.proxy.https port 0
org.gnome.system.proxy.socks host '::1'
org.gnome.system.proxy.socks port 1080
`
	want := Config{
		HTTP:    "127.0.0.1:2088",
		SOCKS:   "[::1]:1080",
		NoProxy: []string{"localhost", "127.0.0.0/8", "::1"},
	}
	if got := parseGSettings(servers + "org.gnome.system.proxy mode 'manual'\n"); !reflect.DeepEqual(got, want) {
		t.Errorf("manual: got %+v, want %+v", got, want)
	}
	if got := parseGSettings(servers + "org.gnome.system.proxy mode 'none'\n"); !reflect.DeepEqual(got, Config{}) {
		t.Errorf("none: got %+v, want an empty config", got)
	}
}
