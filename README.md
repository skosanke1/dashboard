# Go HomeLab Dashboard

A lightweight, single-binary dashboard to organize your self-hosted services. 

## Features
- **Zero Dependencies:** Compiles to a single static binary.
- **Configurable:** Reads from a simple `services.json` file.
- **Responsive:** Works on Mobile and Desktop.
- **Searchable:** Instant filtering via JavaScript.
- **Dark Mode:** Easy on the eyes by default.

## Build Instructions
1. Ensure you have Go installed (`sudo apt install golang` or similar).
2. Run the build command:
   ```bash
   go build -o dashboard main.go