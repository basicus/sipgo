package sip

import "testing"

// Clone must not freeze computed destination: Route added to the clone wins.
func TestRequestCloneDestinationFollowsRoute(t *testing.T) {
	req := NewRequest(INVITE, Uri{User: "b", Host: "127.0.0.1", Port: 5070})
	c := req.Clone()
	c.AppendHeader(NewHeader("Route", "<sip:127.0.0.1:5080;lr>"))
	if d := c.Destination(); d != "127.0.0.1:5080" {
		t.Fatalf("destination %s, want route 127.0.0.1:5080", d)
	}
	if c.Transport() != req.Transport() {
		t.Fatalf("transport %s", c.Transport())
	}

	req.SetDestination("10.0.0.1:5060")
	if d := req.Clone().Destination(); d != "10.0.0.1:5060" {
		t.Fatalf("explicit destination lost: %s", d)
	}
}

// Response clone relayed by a proxy: destination follows the Via left after removing ours.
func TestResponseCloneDestinationFollowsVia(t *testing.T) {
	res := NewResponse(StatusOK, "OK")
	res.AppendHeader(NewHeader("Via", "SIP/2.0/UDP 10.0.0.1:5070;branch=z9hG4bK.a"))
	res.AppendHeader(NewHeader("Via", "SIP/2.0/UDP 10.0.0.2:5080;branch=z9hG4bK.b"))
	c := res.Clone()
	c.RemoveHeader("Via")
	if d := c.Destination(); d != "10.0.0.2:5080" {
		t.Fatalf("destination %s, want next via 10.0.0.2:5080", d)
	}
}
