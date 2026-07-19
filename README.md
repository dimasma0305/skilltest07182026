# Northstar Range Web Exploitation Training

This directory is the repository root for an RSCTF Repository Binding. The
event starts hidden and contains eight `DynamicContainer` challenges under
`Jeopardy/Web/`. Each package includes an import-time Docker build context and
a source-assisted player handout in `dist/`.

Bind this directory as its own Git repository, scan it on an isolated staging
instance, and confirm that all eight source images and attachments complete
before enabling the event. A Repository Binding rescan recreates challenge
rows, so do not use a live event for the first import test.
