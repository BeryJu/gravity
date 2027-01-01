package watcher

import "go.etcd.io/etcd/api/v3/mvccpb"

func WithPrefix[T any]() func(*Watcher[T]) {
	return func(w *Watcher[T]) {
		w.withPrefix = true
	}
}

func WithAfterInitialLoad[T any](callback func()) func(*Watcher[T]) {
	return func(w *Watcher[T]) {
		w.afterInitialLoad = callback
	}
}

func WithBeforeUpdate[T any](callback func(entry T, direction mvccpb.Event_EventType)) func(*Watcher[T]) {
	return func(w *Watcher[T]) {
		w.beforeUpdate = callback
	}
}

// WithDelete sets a function which is called when a key is deleted, for watchers where multiple keys
// share an entry. It returns the entry without the deleted key, and false if nothing is left of it.
func WithDelete[T any](callback func(entry T, kv *mvccpb.KeyValue) (T, bool)) func(*Watcher[T]) {
	return func(w *Watcher[T]) {
		w.onDelete = callback
	}
}

func WithKeyFunc[T any](kf func(key string) string) func(*Watcher[T]) {
	return func(w *Watcher[T]) {
		w.keyFunc = kf
	}
}
