JSON-CLI-ANALYZER (my first CLI)



Core Capabilities

🔍 Recursive Search: Find all matches for a given key in nested structures.

🧾 Pretty Print: Reformat JSON data for easier reading.

✅ Validation & Filtering: Detect malformed JSON and extract data subsets.

🧩 Structured Logging: Write structured logs for debugging or inspection.

⚙️ Dynamic Parsing: Automatically convert stringified values into proper Go types.

📁 Organized Logs: Create dedicated directories for serialized logs.

Getting Started
Prerequisites

Before building:

Go: version 1.20 or newer

Go modules: enabled

Installation
# 1. Clone the repository
git clone https://github.com/yourusername/json-cli-analyzer

# 2. Enter the project folder
cd json-cli-analyzer

# 3. Build the binary
go build

Usage

Run the tool directly:

go run main.go [flags] [input.json]


Or use the compiled binary:

./json-cli-analyzer [flags] [input.json]

CLI Flags
Flag	                      Description	Example
pp pathToJSON	            ||Format and print JSON in readable layout	
findkey key 	            ||Find all occurrences of a key recursively	
filt key value	          ||Filter data by key-value match	
log	                      ||Enable structured logging to a file	



Contributing

Fork the repository

Create a new branch: git checkout -b feature/your-feature

Commit your changes: git commit -m "add new feature"

Push and open a pull request

