package errorpage

import _ "embed"

// shellStylesheet is the compiled stylesheet of the standalone error
// document: the Tailwind output of shell.css, tracked as static/shell.css.
// renderDocumentShell writes it into the document head, so the page is
// styled without reaching for a consumer stylesheet. shell.css names the
// recompile command for a class change in the scanned sources.
//
//go:embed static/shell.css
var shellStylesheet string
