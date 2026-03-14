# go-science-metadata
**This project is a work in progress**

The main idea is to accept different scientific metadata assets, extract the most essential information (title, description, authors, url), and store it in a database or search engine (e.g., Typesense, SQLite, Elasticsearch).

It currently supports ingesting arXiv and DataCite metadata and syncing it to a Typesense server.

I may release a more formal version in the future.

Contributions are welcome!

## Other open metadata datasets or tools
1. OpenAlex. The modern standard for open scholarly metadata (replacing Microsoft Academic Graph). It contains over 250 million works. They provide a massive, free snapshot in JSONL format.
    * It's amazing. Basically the best version of what I was trying to achieve.
2. Crossref. The primary DOI registration agency for scholarly publishing. They offer a free 'Public Data File' containing metadata for over 150 million records. It is provided as a massive collection of JSON files.
3. Unpaywall. A database of open-access scholarly articles. They provide a data dump in JSONL format, which is excellent for finding direct links to PDF files for DOIs.
4. PubMed / MEDLINE. The premier database for biomedical literature. The NIH provides baseline data dumps in XML format.
5. Semantic Scholar (S2ORC / S2AG).  Provides datasets of papers, citations, and abstracts. Available via API and data dumps in JSON format.

6. CORE (COnnecting REpositories). One of the largest aggregations of open access research outputs from repositories and journals globally.
7. DBLP. The premier database for computer science bibliography. They provide their entire dataset as a single, easy-to-parse XML dump.
8. DOAJ (Directory of Open Access Journals). Provides metadata dumps of article-level metadata for open-access journals.
9. Zenodo. A general-purpose open repository operated by CERN. They provide OAI-PMH endpoints and JSON dumps for metadata.
10. Europe PMC. Excellent for life sciences literature. They provide REST APIs and FTP dumps.
11. ORCID Public Data File. While mostly researcher profiles, it contains extensive metadata about researchers' associated works.

## Licenses and Acknowledgements
This project is licensed under [The GNU General Public License v3.0](https://www.gnu.org/licenses/gpl-3.0.en.html).
See the [LICENSE](LICENSE) file for the full license text.

Copyright (C) 2026 Savelii Pototskii (savalione.com)
