### Fixed — `n4kit`: a type index is written through the shared atomic writer

- Two builds of the index of one version no longer share a temporary file, and a failed save leaves none behind.
  Three functions without a caller are gone (#1794).
