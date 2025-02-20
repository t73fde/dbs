# Utilities for database applications

This is a collection of utility functions to build database applications in
[Go](https://go.de/).

* [dbs](/dir?ci=tip): some general utilities.
* [tx](/dir?ci=tip&name=tx): simplifies working with transactions.

It is licensed under the [European Union Public License 1.2 (or
later)](../../../file?name=LICENSE.txt&ci=trunk).

## Usage instructions

To import this library into your own [Go](https://go.dev/) software, you need
to run the `go get` command. Since Go does not handle non-standard software and
platforms well, some additional steps are required.

First, install the version control system [Fossil](https://fossil-scm.org),
which is a superior alternative to Git in many use cases. Fossil is just a
single executable, nothing more. Make sure it is included in your system's
command search path.

Then, run the following Go command to retrieve a specific version of
this library:

    GOVCS=t73f.de:fossil go get t73f.de/r/dbs@HASH

Here, `HASH` represents the commit hash of the version you want to use.

Go currently does not seem to support software versioning for projects managed
by Fossil. This is why the hash value is required. However, this method works
reliably.
