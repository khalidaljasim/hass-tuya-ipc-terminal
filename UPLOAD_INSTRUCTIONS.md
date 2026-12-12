# Upload to your GitHub fork

Repository: https://github.com/khalidaljasim/hass-tuya-ipc-terminal
Branch: `garage-camera-fixes`

1. Extract the ZIP on your computer. GitHub will not extract an uploaded ZIP.
2. Open your fork on GitHub.
3. Open the branch selector showing `main`, type `garage-camera-fixes`, and create
   that branch from `main`.
4. On that branch, choose **Add file -> Upload files**.
5. Drag the extracted files AND the `patches` and `tests` folders into the upload
   area. Upload the contents, not an enclosing ZIP/package folder.
6. Verify the proposed paths before committing:
   - `Dockerfile`
   - `config.yaml`
   - `LOCAL_CHANGES.md`
   - `UPLOAD_INSTRUCTIONS.md`
   - `patches/garage-discovery-safe-logging.patch`
   - `patches/rtp-payload-type.patch`
   - `patches/startup-lifecycle.patch`
   - `tests/rtp_payload_test.go`
   - `tests/startup_lifecycle_test.go`
7. Commit directly to `garage-camera-fixes` with the message:
   `Preserve garage camera discovery, RTP and startup lifecycle fixes`
8. Share the branch URL so the uploaded files can be checked.

Existing upstream files and original patches remain in the fork; do not delete
or replace the entire repository. This package contains only the changed/new
files. `config.yaml` contains empty credential defaults, not saved app options.
Its project URL points to your fork; the app slug and version are preserved.

## Important

Publishing this branch backs up the fixes but DOES NOT automatically switch an
installed Home Assistant app to your fork or protect it from another update
source. That migration needs a separately reviewed plan, preserving app data.
Do not uninstall the running app or add a duplicate app to make that switch.

The `garage-camera-fixes` branch must be deliberately reviewed/merged or selected
as part of the eventual installation source; a fork's default `main` branch does
not automatically contain commits made only to another branch.
