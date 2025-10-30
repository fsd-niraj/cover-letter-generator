# Cover letter generator

This simple programm lets you generate cover letter for various job applications allowing you to modify company name, position, location and date.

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

- r = ROLE
- c = COMPANY
- l = LOCATION
- n = CONTACT
- d = DATE (Optional, default: today's date)
- o = OUTPUT FILE PATH (Optional)

`make cover c="COMPANY_NAME" r="ROLE/POSITION l="LOCATION" n="NUMBER/CONTACT" o="OUTPUT FILE PATH"`
