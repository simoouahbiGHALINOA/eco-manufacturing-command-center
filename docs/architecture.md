# Manufacturing operations architecture

The `internal/commandcenter` package accepts an explicit evaluation time and a set of work-cell shift snapshots. For each validated cell it derives run time, expected capacity, availability, performance, quality, and overall equipment effectiveness (OEE). Performance is capped at 100% of the supplied ideal-rate capacity; OEE is the product of the three ratios.

Assessments are ranked by operational state (maintenance due, stopped, bottleneck, running), then by lower OEE and cell ID. The pure Go calculation does not query a clock, read files, access a network, or send commands to equipment. Thresholds and synthetic input values are demonstration choices, not validated plant policy.

`cmd/demo` illustrates the board using fabricated shift data. `docs/index.html` is static documentation deployed from the `docs/` artifact by the Pages workflow.
