package app

import (
	"slices"
	"testing"
	"time"

	"finallyshell/internal/cloudsync"
	"finallyshell/internal/config"
)

func TestSyncQuickGroupReorderDuringSync(t *testing.T) {
	r := &memRemote{}
	one := newDevice(t, r)
	q := one.a.quick()
	a, b, c := q.AddGroup("Common"), q.AddGroup("Logs"), q.AddGroup("Docker")
	cmd := &config.QuickCommand{Group: a.ID, Text: "uptime", Enter: false}
	q.AddCommand(cmd, "")
	one.sync(t)
	two := newDevice(t, r)
	two.sync(t)
	// One device reorders while the other renames an unrelated group.
	one.use(t)
	one.a.quick().MoveGroup(c.ID, a.ID, false)
	if err := one.a.saveQuick(); err != nil {
		t.Fatal(err)
	}
	one.sync(t)
	two.use(t)
	two.a.quick().Group(b.ID).Name = "System logs"
	// Reorder again after the sync snapshot is taken. The completed
	// download must keep this new order and upload it on the next sync.
	two.a.startSync(false, time.Now())
	if !two.a.quick().MoveGroup(b.ID, a.ID, false) {
		t.Fatal("in-flight group did not move")
	}
	if err := two.a.saveQuick(); err != nil {
		t.Fatal(err)
	}
	two.p.until(t, "group sync", func() bool { return !two.a.sync.running })
	if two.a.sync.err != nil {
		t.Fatal(two.a.sync.err)
	}
	if cloudsync.Equal(two.a.localPayload(), two.a.sync.synced) {
		t.Fatal("in-flight reorder would not trigger the next sync")
	}
	want := []string{b.ID, a.ID, c.ID}
	if got := quickGroupOrder(two.a.quick().Groups); !slices.Equal(got, want) {
		t.Fatalf("in-flight order %v, want %v", got, want)
	}
	two.sync(t)
	one.sync(t)
	for _, d := range []*device{one, two} {
		d.use(t)
		d.a.quickUI.store = nil
		got := d.a.quick()
		if !slices.Equal(quickGroupOrder(got.Groups), want) || got.Group(b.ID).Name != "System logs" {
			t.Fatalf("restart after sync: groups %+v", got.Groups)
		}
		if got.Command(cmd.ID).Group != a.ID || got.Command(cmd.ID).Enter {
			t.Fatal("syncing group order changed a command")
		}
	}
}
