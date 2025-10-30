# Cover letter generator

This simple program lets you generate cover letter for various job applications allowing you to modify company name, position, location and date.

## Prerequisites

Make sure you have [Go](https://go.dev/) installed on your machine.

## Installation

In your terminal, run the following command.

`git clone git@github.com:fsd-niraj/cover-letter-generator.git`

OR simply [fork](https://github.com/fsd-niraj/cover-letter-generator/fork) the repo.

`cd cover-letter-generator`

Edit `template.txt` as per your cover letter content and replace dynamic values as following:

- Role → {ROLE}
- Company name → {COMPANY}
- Location → {LOCATION}
- Contact → {CONTACT}

## Run the program

### Parameters

- `r` = ROLE
- `c` = COMPANY
- `l` = LOCATION
- `n` = CONTACT
- `d` = DATE (Optional, default: today's date)
- `o` = OUTPUT FILE PATH (Optional)

`mv sample.env .env`

`make cover c="COMPANY_NAME" r="ROLE/POSITION l="LOCATION" n="NUMBER/CONTACT" o="OUTPUT FILE PATH"`

## To make it accessible from anywhere on your terminal.

```
cd ~
mkdir scripts
touch cover-gen #[cover-gen] can be named anything you wish to set command name
nano cover-gen
```

paste the following into cover-gen

```
#!/bin/bash
cd <project-file-path>
make cover "$@"
```

paste the following in `~/.zshrc` or `~/.bashrc`

```
export PATH="$HOME/scripts:$PATH"
```

Now in your terminal run the following command without `cd` into project folder.

```
cover-gen c="COMPANY_NAME" r="ROLE/POSITION l="LOCATION" n="NUMBER/CONTACT" o="OUTPUT FILE PATH"
```
