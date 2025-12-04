# Security FFI

This project provides a Foreign Function Interface (FFI) for Rust functions that generate and verify HMAC signatures. The library exposes two main functions, `sig_with_hmac` and `get_hmac_from_packet`, which can be called from C or other languages that support C-style FFI.

## Functions

### `sig_with_hmac`

```c
const char* sig_with_hmac(const char* cmd_str, const char* secret_key);
```

Generates an HMAC signature for the given command string using the provided secret key. Returns a pointer to a string containing the signature or an error message.

### `get_hmac_from_packet`

```c
const char* get_hmac_from_packet(const char* data_receive, const char* secret_key);
```

Retrieves the command from a packet after verifying the HMAC. Returns a pointer to the command string or an error message.

## Building the Library

To build the library, ensure you have Rust and Cargo installed. Then, run the following command in the project root directory:

```bash
cargo build --release
```

This will compile the Rust code into a dynamic library (DLL or SO) located in the `target/release` directory.

## Using the Library in C

To use the compiled library in a C project, include the header file that declares the functions and link against the generated library. Ensure that the library is accessible in your project's library path.

## Error Handling

Since C does not support Rust's error handling, the functions return pointers to strings. A return value of `NULL` indicates an error, while a valid pointer indicates success. Always check for `NULL` before using the returned string.

## Example Usage

Here is a simple example of how to use the library in C:

```c
#include <stdio.h>

extern const char* sig_with_hmac(const char* cmd_str, const char* secret_key);
extern const char* get_hmac_from_packet(const char* data_receive, const char* secret_key);

int main() {
    const char* secret = "my_secret";
    const char* cmd = "example_command";

    const char* packet = sig_with_hmac(cmd, secret);
    if (packet == NULL) {
        printf("Error generating HMAC\n");
        return 1;
    }

    const char* command = get_hmac_from_packet(packet, secret);
    if (command == NULL) {
        printf("Error retrieving command\n");
        return 1;
    }

    printf("Command: %s\n", command);
    return 0;
}
```

## License

This project is licensed under the MIT License. See the LICENSE file for more details.