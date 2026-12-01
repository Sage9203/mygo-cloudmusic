package mygo

import "testing"

// A second launch accepted during startup is queued until the application is ready.
func TestQueueSecondInstanceUntilReady(t *testing.T) {
	App.mu.Lock()
	ready, old := App.ready, App.whenReady
	App.ready, App.whenReady = false, nil
	App.mu.Unlock()
	t.Cleanup(func() {
		App.mu.Lock()
		App.ready, App.whenReady = ready, old
		App.mu.Unlock()
	})

	deliverSecondInstance(secondInstanceMessage{WorkingDir: "/work"})
	App.mu.Lock()
	defer App.mu.Unlock()
	if len(App.whenReady) != 1 {
		t.Fatalf("queued %d callbacks before Ready", len(App.whenReady))
	}
}
