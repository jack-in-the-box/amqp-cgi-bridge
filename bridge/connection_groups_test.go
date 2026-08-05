package bridge

import "testing"

func queueNames(queues []Queue) []string {
	names := make([]string, 0, len(queues))
	for _, q := range queues {
		names = append(names, q.Name)
	}
	return names
}

func TestGroupByURLKeepsOneGroupForASingleURL(t *testing.T) {
	targets := []ConsumerTarget{
		{URL: "amqp://u:p@host:5672/pdf", Queue: Queue{Name: "a"}},
		{URL: "amqp://u:p@host:5672/pdf", Queue: Queue{Name: "b"}},
	}

	groups := GroupByURL(targets)

	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
	if got := queueNames(groups[0].Queues); got[0] != "a" || got[1] != "b" {
		t.Errorf("expected queues in declaration order [a b], got %v", got)
	}
}

func TestGroupByURLSplitsInterleavedURLsPreservingOrder(t *testing.T) {
	targets := []ConsumerTarget{
		{URL: "amqp://u:p@host:5672/pdf", Queue: Queue{Name: "pdf-1"}},
		{URL: "amqp://u:p@host:5672/xp", Queue: Queue{Name: "xp-1"}},
		{URL: "amqp://u:p@host:5672/pdf", Queue: Queue{Name: "pdf-2"}},
	}

	groups := GroupByURL(targets)

	if len(groups) != 2 {
		t.Fatalf("expected 2 groups, got %d", len(groups))
	}
	if groups[0].URL != "amqp://u:p@host:5672/pdf" {
		t.Errorf("expected first group to be the first URL seen, got %q", groups[0].URL)
	}
	if got := queueNames(groups[0].Queues); len(got) != 2 || got[0] != "pdf-1" || got[1] != "pdf-2" {
		t.Errorf("expected [pdf-1 pdf-2] in the first group, got %v", got)
	}
	if got := queueNames(groups[1].Queues); len(got) != 1 || got[0] != "xp-1" {
		t.Errorf("expected [xp-1] in the second group, got %v", got)
	}
}

func TestGroupByURLReturnsNoGroupWithoutTargets(t *testing.T) {
	if groups := GroupByURL(nil); len(groups) != 0 {
		t.Errorf("expected no group, got %d", len(groups))
	}
}

func TestVhostOfExtractsVhostWithoutCredentials(t *testing.T) {
	if got := VhostOf("amqp://user:secret@host:5672/xaitproposal-01"); got != "xaitproposal-01" {
		t.Errorf("expected vhost xaitproposal-01, got %q", got)
	}
}

func TestVhostOfReturnsRootWhenPathIsEmpty(t *testing.T) {
	if got := VhostOf("amqp://user:secret@host:5672"); got != "/" {
		t.Errorf("expected /, got %q", got)
	}
}

func TestVhostOfDoesNotLeakCredentialsOnMalformedURL(t *testing.T) {
	got := VhostOf("amqp://user:secret@ho st:5672/x")
	if got != "unknown" {
		t.Errorf("expected unknown for a malformed URL, got %q", got)
	}
}
