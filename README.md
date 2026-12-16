# readwiki

readwiki is a small web server that shows a folder of Markdown files as a
read-only wiki. It has no editor, search, or sidebar. It only renders each
page.

## Install

    go install github.com/kzmdstu/readwiki@latest

## Usage

    readwiki [-addr :8000] entry.md

The given file becomes the front page, and its folder becomes the root.
Files are rendered on every request, so edits show up right away.

- Markdown is rendered with GitHub Flavored Markdown.
- Headings get GitHub-style IDs, including non-ASCII headings such as
  Korean.
- The page title is the first `#` heading. Without one, it comes from the
  file name: `read-wiki.md` becomes "Read Wiki".
- Other files, such as images, are served as they are.

Paths with a part that starts with `_` or `.` return 404, so you can keep
private notes in a folder like `_notes`. Folders are not listed.

## License

BSD 2-Clause. See LICENSE.
