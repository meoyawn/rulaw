enum paper_mode {
	PAPER_MIXED,  // pages without a text layer go through the text recognition of macOS
	PAPER_IMAGES, // all pages do
	PAPER_TEXT,   // none do, pictures are left out
};

// paper_read returns the lines of a PDF from the page with index first, one per row:
// page, x, y, width, height (shares of the page), "text" or "scan", words.
// The result and *problem must be freed; NULL means failure.
char *paper_read(const char *path, unsigned long first, enum paper_mode mode, char **problem);
