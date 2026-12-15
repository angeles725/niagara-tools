### Fixed — stub-compile baseline covers the rpc-endpoint, servlet-data and bajascript-data templates

- The three templates added on main read slotomatic-generated getters (`getScope()`, `getPoints()`) that the signature-only stubs cannot model before `:slotomatic` runs, so the stub-compile gate refused the rebased branch. They are now baselined with the same reason as the other templates with pre-slotomatic slots (#1571).
