package sip

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIPv6MessageAddresses(t *testing.T) {
	via := func(host string, params ...string) *ViaHeader {
		p := NewParams()
		for i := 0; i+1 < len(params); i += 2 {
			p.Add(params[i], params[i+1])
		}
		return &ViaHeader{ProtocolName: "SIP", ProtocolVersion: "2.0", Transport: "UDP", Host: host, Port: 5070, Params: p}
	}

	t.Run("Destination", func(t *testing.T) {
		var u Uri
		require.NoError(t, ParseUri("sip:1001@[2001:db8::1]:5080", &u))
		assert.Equal(t, "[2001:db8::1]:5080", NewRequest(INVITE, u).Destination())
		var u2 Uri
		require.NoError(t, ParseUri("sip:[2001:db8::1]", &u2))
		assert.Equal(t, "[2001:db8::1]:5060", NewRequest(INVITE, u2).Destination())
		// host built without brackets
		assert.Equal(t, "[2001:db8::1]:5060", NewRequest(INVITE, Uri{Host: "2001:db8::1"}).Destination())
		assert.Equal(t, "192.0.2.1:5060", NewRequest(INVITE, Uri{Host: "192.0.2.1"}).Destination())
	})

	t.Run("SourceVia", func(t *testing.T) {
		req := NewRequest(INVITE, Uri{Host: "2001:db8::1"})
		req.AppendHeader(via("2001:db8::2"))
		assert.Equal(t, "[2001:db8::2]:5070", req.Source())

		req = NewRequest(INVITE, Uri{Host: "2001:db8::1"})
		req.AppendHeader(via("2001:db8::2", "received", "2001:db8::3", "rport", "6000"))
		assert.Equal(t, "[2001:db8::3]:6000", req.Source())
	})

	t.Run("ResponseDestination", func(t *testing.T) {
		req := NewRequest(INVITE, Uri{Host: "2001:db8::1"})
		req.AppendHeader(via("2001:db8::2"))
		res := NewResponseFromRequest(req, 200, "OK", nil)
		res.SetDestination("")
		assert.Equal(t, "[2001:db8::2]:5070", res.Destination())
	})
}
