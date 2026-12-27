# Function Development Documentation

This directory contains detailed documentation for developing, deploying, and managing functions and processes on the trezo-funk platform.

**Note:** Don't start with the cheat sheet. You will need some basic understanding of the function types before it will be useful to you.

## Contract version

**Current version: 1.0**

These pages are the only documentation of the contract between the server and the code deployed to it: HTTP endpoints, `META_*` and `SRV_*` variables, input and output, exit codes and process lifecycle. Other repositories, such as `trezo-functions`, record the version they need. Code that needs version `X.Y` works with a server whose contract has the same major version `X` and at least the minor version `Y`.

Increase the version in the same commit as the change to the contract, and add a row here:

- **Major**: deployed code may have to change.
- **Minor**: something was added, and existing code keeps working.

Corrections to the text that do not change the server's behavior need no new version.

| Version | Changes |
| ------- | ------- |
| 1.0     | First numbered version |

## Pages

* [Cheat sheet](01-cheat-sheet.md) - Implementation cheat sheet and quick reference for function types and variables.
* [Default Functions](02-function-default.md) - Guide to creating standard on-demand functions.
* [Internal Functions](03-function-internal.md) - Guide to creating secure, internal-only functions.
* [Upload and Download](04-function-upload-download.md) - Persist user files, quota, list, and download.
* [User Authentication](05-function-user-auth.md) - Creating functions for login and sign-up flows.
* [Processes](06-process.md) - Developing long-running background processes.
* [Function-to-Function Execution](07-function-to-function-exe.md) - Patterns and protocols for inter-function communication.
* [Deployment](08-deployment.md) - API reference, runtime selection (`META_RUNTIME`), and deployment details.
* [Binary Compatibility](09-binary-compatibility.md) - Native binary requirements and Node runtime artifact policy.
