# ODF Lightspeed RAG content

This repo holds the OpenShift Data Foundation docs used to build a retrieval image for OpenShift Lightspeed. One build contains one doc version, plus the disaster recovery recipes.

The versions are the directories under `downloads/` and `parsed/`.

## Download and parse

The PDFs and markdown for these versions are already in the repo. Download and parse again only when the docs change. Do not scrape unnecessarily, and be mindful of rate limits.

`make download DOCS_VERSION=4.22` saves the chapter PDFs to `downloads/4.22/`.

`make parse DOCS_VERSION=4.22` turns those PDFs into markdown in `parsed/4.22/`.

Set `DOCS_VERSION` to a version directory under `downloads/` and `parsed/`.

## Questions

`questions/<version>/questions.txt` has one check per line:

```
question|expected-page
```

The expected page is a token in the retrieved document path. The retrieval workflow reads the file for the version it builds.

## Image

`make build-odf-rag DOCS_VERSION=4.22` builds the image. The Containerfile embeds `parsed/<version>/` and `markdown/recipes/`, names the index `vector_db_index`, and copies the database to `/rag/vector_db`.

The Generate RAG Image and Check retrieval workflows build the version passed as `doc_version`. Check retrieval also runs that version's questions.
