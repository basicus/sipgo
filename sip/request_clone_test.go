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
