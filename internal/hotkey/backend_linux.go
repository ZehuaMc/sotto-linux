package hotkey

import (
	"fmt"
	"sync"

	"github.com/egoist/mygo"
)

type desktopBinding struct {
	keys     string
	answered bool
}

type systemBackend struct {
	mu       sync.Mutex
	bindings map[string]*desktopBinding
}

func NewBackend() Backend {
	return &systemBackend{bindings: make(map[string]*desktopBinding)}
}

func (b *systemBackend) Register(accel string, activate func()) error {
	return b.RegisterDesktop(accel, "", activate, func() {})
}

func (b *systemBackend) RegisterDesktop(accel, label string, activate, changed func()) error {
	binding := &desktopBinding{}
	b.mu.Lock()
	if b.bindings[accel] != nil {
		b.mu.Unlock()
		return ErrSystemRegistration
	}
	b.bindings[accel] = binding
	b.mu.Unlock()
	err := mygo.GlobalShortcut.RegisterWith(accel, mygo.GlobalShortcutOptions{
		Description: label,
		OnKeys: func(keys string) {
			if b.acceptKeys(accel, binding, keys) {
				changed()
			}
		},
	}, activate)
	if err == nil {
		return nil
	}
	b.mu.Lock()
	if b.bindings[accel] == binding {
		delete(b.bindings, accel)
	}
	b.mu.Unlock()
	return fmt.Errorf("%w: %w", ErrSystemRegistration, err)
}

func (b *systemBackend) acceptKeys(accel string, binding *desktopBinding, keys string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.bindings[accel] != binding {
		return false
	}
	binding.keys, binding.answered = keys, true
	return true
}

func (b *systemBackend) DesktopKeys(accel string) (string, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if binding := b.bindings[accel]; binding != nil {
		return binding.keys, binding.answered
	}
	return "", false
}

func (*systemBackend) RegisterEscape(func()) (func(), error) { return nil, nil }

func (b *systemBackend) Unregister(accel string) {
	b.mu.Lock()
	delete(b.bindings, accel)
	b.mu.Unlock()
	mygo.GlobalShortcut.Unregister(accel)
}

func (b *systemBackend) Close() {
	b.mu.Lock()
	clear(b.bindings)
	b.mu.Unlock()
	mygo.GlobalShortcut.UnregisterAll()
}
