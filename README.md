# go-formatter

## Info
Create a command line text normalizer for markdown (md) files. It takes a messy input file and outputs a clean, consistent version. Think of it like `gofmt`, but for writing instead of code.

## What the program is supposed to do
Read an input file `.md`, apply the formatting rules in order and write the result to a new output file `.md`.

## Rules to implement

1. **Headings**: Ensure there is exactly one space after "#", "##", "###", etc.
```console
#Title         => # Title
##Second Title => ## Second Title
```

2. **Lists**: Normalize all list markers to "-" with one space after. Meaning, replace "*" and "+" list items with "-"

```console
* First item with asterisk   => - First item with asterisk
+ Second item with plus      => - Second item with plus
- Third item already correct => - Third item already correct
*Fourth item with no space   => - Fourth item with no space
```

3. **Links**: Remove extra spaces inside markdown links.
```console
Check this [Go Docs]( https://go.dev )   => Check this [Go Docs](https://go.dev)
And this [Site](  https://example.com  ) => And this [Site](https://example.com)
No change here: [Ok](httpe://ok.com)     => No change here: [Ok](httpe://ok.com)
```
4. **Blank lines**: Collapse 3 or more consecutive blank line between each other down to two. Keep paragraphs separated, but don't leave huge gaps

```console
Paragraph one.





Paragraph two.





Paragraph three.





Paragraph four.

to become the example below.
---------------------------------------------------------------

Paragraph one.


Paragraph two.


Paragraph three.


Paragraph four.
```

5. **Emphasis Spacing**: Ensure "**bold**" and "*italic*" don't run directly into the next word without a space.
```console
This is **bold**word stuck together.      => This is **bold** word stuck together.
And this *italic*word with no spacing.    => And this *italic* word with no spacing.
Correct: **bold** word and *italic* word. => Correct: **bold** word and *italic* word.
```



## Usage

```console
go run . input.md output.md
```
