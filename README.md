 # HTML to ENEX Converter

A Go program to convert HTML files (exported from Apple Notes using Exporter) to Evernote ENEX format.

## Usage

```bash
go run main.go -input <input_directory> -output <output_directory>
```

### Flags

- `-input`: Input directory containing HTML files (default: current directory)
- `-output`: Output directory for ENEX files (default: `./enex`)

### Examples

Convert HTML files from a directory:
```bash
go run main.go -input ~/Documents/exported_notes -output ~/Documents/enex_notes
```

Convert from current directory:
```bash
go run main.go
```

## How It Works

1. Recursively walks through the input directory to find all `.html` files
2. For each HTML file:
   - Extracts the title from the HTML's `<title>` tag, `<h1>` tag, or uses the filename
   - Creates an ENEX note with the HTML content
   - Stamps the current date/time as created and updated timestamps
3. Writes the ENEX files to the output directory (flattened structure - no subdirectories maintained)

## Output Format

Each HTML file is converted to a single `.enex` file that can be imported directly into Evernote.

The ENEX format includes:
- Note title
- Created and updated timestamps
- HTML content as preserved from the original file
