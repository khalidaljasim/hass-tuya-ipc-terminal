# Garage-camera compatibility fixes

Based on MJP-76/hass-tuya-ipc-terminal 1.0.7, with the upstream Go source
pinned to `d65b3e9babb4829176290b4d53195d62636f00bf`.

## Included changes

- Discover combined garage cameras in Tuya category `ckmkzq`.
- Use INFO logging rather than TRACE, which can disclose connection details.
- Normalize outgoing video RTP payload type to 96 to match the RTSP SDP.
  Preserve marker bits, payload contents and the original incoming packet.
- Bound MQTT/WebRTC handshake waits and support startup cancellation.
- Release camera locks during startup and network teardown; avoid holding the
  shared server lock while waiting for a camera.
- Clean up partially initialized bridges, suppress duplicate startup and prevent
  old cleanup from removing a replacement stream.
- Synchronize waiter error reads with completion.
- Enforce lifecycle and RTP regression tests in the Docker build.

The handshake deadline is 30 seconds. Existing HTTP calls retain their separate
30-second timeout; this is not a hard deadline for the entire startup function.

## Validation

- Reproduced shared-lock blocking against the old code with a regression test.
- Patched lifecycle and RTP tests passed ten consecutive runs.
- `go vet ./pkg/rtsp ./pkg/utils` passed.
- Full application compiled successfully with CGO disabled.
- Updated app produced H.265 video RTP packets with payload type 96 from both
  tested endpoints. This does not prove browser playback or long-term stability.
- Race-detector testing was not performed.

## Build and updates

The Dockerfile applies the original patches first, followed by discovery,
payload-type and startup-lifecycle patches, then runs:

```sh
CGO_ENABLED=0 go test ./pkg/rtsp ./pkg/utils -count=10 -timeout=90s
CGO_ENABLED=0 go build -o /out/tuya-ipc-terminal .
```

Rebuilding or updating only this app is required to activate code changes.
Restarting an existing container does not rebuild its binary. Home Assistant
Core does not need a restart. Retain saved app options and session data.

Review upstream changes before merging them. Keep the source pin unless a newer
revision has been deliberately tested against every patch and regression test.

## Limitations and safety

Tuya cloud authentication and WebRTC negotiation are still required; fully local
video is not established. Browser H.265 support varies. Motion detection and local
garage-door control are not implemented or verified by these changes.

Do not expose RTSP to the public internet. Do not operate garage controls or send
talkback commands as a video test. Never commit app options, sessions, credentials,
logs or device/account exports.
