# Trust boundaries

The caller controls templates, component code and loaders. Treat interpolated data as untrusted. Escape it in context before interpolation. Raw HTML, styles, links and comments may pass through unchanged. Never use compilation to sanitize user HTML.

The parser counts source bytes, elements and open tags. Included documents share the same budget. Paths use a virtual root, with no ambient file or network access. A loader must enforce its own backing store boundary and cap reads. Do not follow links out of that store. Reject cycles and stop when an include limit is reached.

Review changes with boundary tests, malformed documents and fuzzing. Keep output limits in place when rendering repeated content. Use a separate process with resource limits if you accept templates outside your trust boundary.
