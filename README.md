# Project
`gloc` is a Go rewrite of `[cloc]`(https://github.com/AlDanial/cloc), which was also inspired by `[tokei]`(https://github.com/XAMPPRocky/tokei)

## Usage -

```bash
USAGE:
    gloc [FLAGS] [OPTIONS] [PATH]

DESCRIPTION:
    Count lines of code in your project with blazing speed. Supports multiple
    programming languages and provides detailed statistics including files,
    blank lines, comments, and code lines. Can also display file sizes.

ARGUMENTS:
    PATH                  Path to directory to analyze
                          [Optional] Defaults to current directory (.)

FLAGS:
    --no-dotfiles              Exclude files and directories starting with dot [default: false]
    -s                         Show file sizes and sort output by size (largest first) [default: false]
    --workers                  Number of concurrent worker threads [default: 32]
    --help, -h                 Display this help message and exit
    --version, -v              Displays the version
```

You can also run `gloc --help` to get a list of all of the available commands.

![Screenshot](./asset/Screenshot%20(145).png)

## Installation -
You can either -
- Install it using `Go` -
    ```bash
    go install github.com/architmishra-15/gloc
    ```
- Build it from source, since the project does not rely on any third party dependencies, it can directly be build -
    ```bash
    git clone https://github.com/architmishra-15/gloc.git
    cd gloc
    go build -ldflags "-s -w" .
    ```
- You can also install the pre-built binaries from the [release](https://github.com/architmishra-15/gloc/releases) page.

After getting the binary from either of the above ways, add it to PATH.


## License -
The Project is licensed under AGPL. View the [License](./LICENSE) for more details.
