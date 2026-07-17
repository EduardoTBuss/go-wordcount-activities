# Word Counting in Go — Activities A, B and C

Single repository with the three word-counting activities from the course on
**AI-assisted software development**, taught by Prof. [Gerson Geraldo H.
Cavalheiro](https://wp.ufpel.edu.br/gersonc/) at the **Federal University of
Pelotas (UFPel)**, Brazil. Prof. Cavalheiro is a Full Professor at UFPel
working on parallel and high-performance processing, programming languages,
and concurrent programming.

The activities explore, in Go, the same core problem — counting word
frequencies in a text — from three angles: a sequential vs. concurrent
implementation, a performance comparison between the two, and automated
testing built with critical use of an AI tool.

All activities were developed with the support of **Claude Code** (Anthropic)
as the AI tool, and each activity folder contains its own record of how the
AI was used and evaluated critically.

## Repository layout

| Folder | Activity | Topic |
|---|---|---|
| [`activity-a/`](activity-a/) | A | Sequential vs. concurrent word counter — the sequential version serves as the reference to validate the concurrent one. |
| [`activity-b/`](activity-b/) | B | Concurrent word-frequency counter — sequential × concurrent performance comparison (top-20 words, measuring when concurrency actually pays off). |
| [`activity-c/`](activity-c/) | C | Automated testing in Go with AI support — the `CountWords` function validated by tests using the standard `testing` package. |

## Running the tests

Each folder is an independent Go module — enter the desired folder and run:

```bash
(cd activity-a && go test)   # activity A tests
(cd activity-b && go test)   # activity B tests
(cd activity-c && go test)   # activity C tests
```

Detailed instructions (including how to run the programs of activities A
and B) are in each folder's README.
