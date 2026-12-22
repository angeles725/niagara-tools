### Fixed — `station-snapshot.sh` fails when it could not read part of the station (#1795)

- A folder or file under `history/`, or a station folder that cannot be listed, is now a FAIL row with its path and exit 1.
  Before, the run ended well, the manifest left the folder out, and an unreadable file was recorded with 0 bytes.
