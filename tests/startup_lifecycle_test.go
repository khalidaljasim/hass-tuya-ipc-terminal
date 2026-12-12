package rtsp

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"tuya-ipc-terminal/pkg/storage"
	"tuya-ipc-terminal/pkg/utils"
)

func requireLifecycleSignal(t *testing.T, done <-chan struct{}, message string) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal(message)
	}
}

func testLifecycleStream(server *RTSPServer) *CameraStream {
	return NewCameraStream(&storage.CameraInfo{
		DeviceID: "test-camera", DeviceName: "Test Camera",
	}, "hd", nil, nil, server)
}

func assertLifecycleServerUnlocked(t *testing.T, server *RTSPServer) {
	t.Helper()
	acquired := make(chan struct{})
	go func() {
		server.mutex.Lock()
		server.mutex.Unlock()
		close(acquired)
	}()
	requireLifecycleSignal(t, acquired, "one blocked camera held the shared server lock")
}

func TestLifecycleClientCleanupDoesNotBlockOtherCamera(t *testing.T) {
	server := NewRTSPServer(0, nil)
	stream := testLifecycleStream(server)
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	server.clients["blocked"] = &RTSPClient{conn: conn, stream: stream}
	stream.mutex.Lock()
	done := make(chan struct{})
	go func() { server.removeClient("blocked"); close(done) }()
	// Wait until cleanup has actually reached the per-camera lock.
	until := time.Now().Add(time.Second)
	for {
		server.mutex.RLock()
		_, present := server.clients["blocked"]
		server.mutex.RUnlock()
		if !present {
			break
		}
		if time.Now().After(until) {
			stream.mutex.Unlock()
			t.Fatal("client cleanup did not start")
		}
		time.Sleep(time.Millisecond)
	}
	assertLifecycleServerUnlocked(t, server)
	stream.mutex.Unlock()
	requireLifecycleSignal(t, done, "cleanup did not finish after camera unlocked")
}

func TestLifecycleInactiveCleanupDoesNotBlockOtherCamera(t *testing.T) {
	server := NewRTSPServer(0, nil)
	stream := testLifecycleStream(server)
	stream.lastActivity = time.Now().Add(-10 * time.Minute)
	stream.connecting = true
	server.streams[stream.streamId] = stream
	stream.mutex.Lock()
	done := make(chan struct{})
	go func() { server.cleanupInactiveStreams(); close(done) }()
	time.Sleep(10 * time.Millisecond)
	assertLifecycleServerUnlocked(t, server)
	stream.mutex.Unlock()
	requireLifecycleSignal(t, done, "inactive cleanup did not finish")
}

func TestLifecycleStopReleasesCameraLockBeforeBridgeCleanup(t *testing.T) {
	stream := testLifecycleStream(nil)
	stream.connecting = true
	stream.webrtcBridge.mutex.Lock()
	done := make(chan struct{})
	go func() { stream.stopStream(); close(done) }()
	// Stop cancels the bridge before waiting for its startup mutex.
	select {
	case <-stream.webrtcBridge.ctx.Done():
	case <-time.After(time.Second):
		stream.webrtcBridge.mutex.Unlock()
		t.Fatal("bridge startup was not cancelled")
	}
	acquired := make(chan struct{})
	go func() {
		stream.mutex.Lock()
		stream.mutex.Unlock()
		close(acquired)
	}()
	requireLifecycleSignal(t, acquired, "bridge cleanup held the per-camera mutex")
	stream.webrtcBridge.mutex.Unlock()
	requireLifecycleSignal(t, done, "bridge cleanup did not finish")
}

func TestLifecycleOldCleanupPreservesReplacementStream(t *testing.T) {
	server := NewRTSPServer(0, nil)
	old := testLifecycleStream(server)
	replacement := testLifecycleStream(server)
	server.streams[old.streamId] = replacement
	old.connecting = true
	old.stopStream()
	if server.streams[old.streamId] != replacement {
		t.Fatal("old stream cleanup removed its replacement")
	}
}

func TestLifecycleStartupTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	waiter := &utils.Waiter{}
	if err := waitForStartup(ctx, waiter); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
	done := make(chan struct{})
	go func() { _ = waiter.Wait(); close(done) }()
	requireLifecycleSignal(t, done, "timed-out startup stranded a waiter")
}

func TestLifecycleStopCancelsPendingStartup(t *testing.T) {
	stream := testLifecycleStream(nil)
	done := make(chan error, 1)
	go func() { done <- waitForStartup(stream.webrtcBridge.ctx, &stream.webrtcBridge.waiter) }()
	stream.webrtcBridge.Stop()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("stop did not release startup")
	}
	// Cleanup must be idempotent, including partially initialized bridges.
	stream.webrtcBridge.Stop()
}

func TestLifecycleDuplicateStartupIsSuppressed(t *testing.T) {
	stream := testLifecycleStream(nil)
	stream.starting = true
	done := make(chan struct{})
	go func() { stream.startStream(); close(done) }()
	requireLifecycleSignal(t, done, "duplicate startup tried to connect again")
}

func TestLifecycleRecentOrActiveClientsAreNotCleaned(t *testing.T) {
	server := NewRTSPServer(0, nil)
	stream := testLifecycleStream(server)
	stream.connecting = true
	server.streams[stream.streamId] = stream
	server.cleanupInactiveStreams()
	if server.streams[stream.streamId] != stream {
		t.Fatal("cleanup removed a recent stream")
	}
	stream.lastActivity = time.Now().Add(-10 * time.Minute)
	stream.clients["viewer"] = &RTSPClient{}
	server.cleanupInactiveStreams()
	if server.streams[stream.streamId] != stream {
		t.Fatal("cleanup removed a stream with a viewer")
	}
}
