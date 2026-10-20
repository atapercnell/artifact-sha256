# Artifact SHA-256

Record the contents of a build directory and verify them later. The checker reports added, missing, and modified files by relative path.

## Build

Requires Go 1.20 or later and uses only the standard library.

    go build -o /tmp/artifact-sha256 main.go

## Record a build

Save the manifest outside the directory you're hashing.

    mkdir -p release
    printf '%s\n' 'version=1' > release/version.txt
    /tmp/artifact-sha256 snapshot release > release.sha256.json

The JSON manifest maps relative paths to lowercase SHA-256 digests. Paths use forward slashes on every platform. Each digest covers file contents, so permission or timestamp changes do not alter the result.

## Check a copy

    cp -R release release-copy
    /tmp/artifact-sha256 verify release-copy release.sha256.json

The verifier scans both the manifest and the current directory. Symbolic links are skipped, and regular files are streamed in chunks. This keeps memory use independent of the size of the largest file.

## Read the differences

    printf '%s\n' 'version=2' > release-copy/version.txt
    touch release-copy/new.txt
    /tmp/artifact-sha256 verify release-copy release.sha256.json

The report will include one added path and one changed path. Removing a file from the copy produces a missing entry. Each row starts with its status followed by a tab and the relative path, so simple shell tools can consume the report.

| Exit code | Meaning |
| --- | --- |
| 0 | Command succeeded or the directory matches |
| 1 | At least one file differs |
| 2 | Invalid arguments or an input/output error |

For release checks, keep the manifest in a trusted location. The hash comparison assumes the manifest is authentic.
