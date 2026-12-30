# Orunmila

Orunmila is a command-line tool for organizing tagged text entries in a local
SQLite database. An entry can have more than one tag, so there is no need to
keep a separate copy for each collection.

[Source code](https://github.com/proditis/orunmila) ·
[Releases](https://github.com/proditis/orunmila/releases) ·
[Report an issue](https://github.com/proditis/orunmila/issues)

## Installation

Choose a binary for your platform from the
[latest release](https://github.com/proditis/orunmila/releases/latest), or
install from source with Go and a C compiler. The SQLite driver uses cgo.

```sh
CGO_ENABLED=1 go install github.com/proditis/orunmila@latest
```

If you are working from a checkout, build the whole package from the repository
root rather than compiling just the main file:

```sh
CGO_ENABLED=1 go build -o orunmila .
```

## Find your way around

```sh
orunmila -help
orunmila info -help
```

The first command lists the global options and subcommands. For help with a
single subcommand, put `-help` **after** its name.

| Command | Purpose |
| --- | --- |
| `info` | Show the database name, version and description. |
| `describe` | Set the database description. |
| `add` | Add entries from the command line. |
| `import` | Read entries from text files. |
| `search` | Look up entries in the database. |
| `vacuum` | Rebuild the database file to reclaim unused space. |

## Which database am I using?

By default, Orunmila uses `orunmila.db` in the current working directory.
Running from a different directory can therefore select a different file.
Use the global `-db` option **before** the subcommand to select a file explicitly.

For example, in a writable directory, create a small catalog, give it a
description and verify which catalog is open:

```sh
orunmila -db books.db describe "Books to read"
orunmila -db books.db info
```

The output should include `[description]: Books to read`. If it does not,
check the working directory and the path passed to `-db`. Use an absolute path
when you want to access the same database from different directories.
