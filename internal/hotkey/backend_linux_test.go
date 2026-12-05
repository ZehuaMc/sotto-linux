package hotkey

import "testing"

func TestDesktopBindingChecksRegistrationIdentity(t *testing.T) {
	// A delayed Portal result must not revive a cleared registration or
	// overwrite the result of a different registration of the same key.
	key := "Ctrl+Alt+A"
	b := NewBackend().(*systemBackend)
	old := &desktopBinding{}
	b.bindings[key] = old
	if _, answered := b.DesktopKeys(key); answered {
		t.Fatal("pending registration already has an answer")
	}
	b.acceptKeys(key, old, "")
	if keys, answered := b.DesktopKeys(key); keys != "" || !answered {
		t.Fatalf("declined registration: %q, answered %t", keys, answered)
	}
	delete(b.bindings, key)
	if b.acceptKeys(key, old, "Ctrl+Alt+A") {
		t.Fatal("cleared registration came back")
	}
	current := &desktopBinding{}
	b.bindings[key] = current
	b.acceptKeys(key, current, "Meta+K")
	if b.acceptKeys(key, old, "Ctrl+Alt+A") {
		t.Fatal("accepted an answer from an obsolete registration")
	}
	if keys, answered := b.DesktopKeys(key); keys != "Meta+K" || !answered {
		t.Fatalf("desktop keys: %q, answered %t", keys, answered)
	}
}
