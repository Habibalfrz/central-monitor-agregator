# Task 1 Report

## Status
DONE

## Commits Made
- `b5e7e3d`: chore: setup backend Go project structure

## Verification
- Created `/backend` folder with `cmd`, `internal`, and `pkg` subdirectories.
- Initialized Go module (`go mod init sistem-icu-backend`) successfully in the `/backend` directory.
- Confirmed the generated `go.mod` file contains `module sistem-icu-backend`.

## Concerns
- None. Note that empty directories (`cmd`, `internal`, `pkg`) are not tracked by Git until they contain files (e.g. `.gitkeep` or source files), but the folder structure has been created on the filesystem and the `go.mod` file was committed.