# Rattlery seeds

This repo holds the twelve seed packages Rattlery publishes first, and mkpkg, the small tool that packs one into a canonical archive. Every package is written in Rattle's Rust dialect and licensed Apache-2.0.

GitHub Actions builds and proves each package with Bazel and the Rattle toolchain, then publishes the result to Rattlery. Nothing is built on the hub, and the workflow holds no secrets: publishing uses the run's GitHub identity.

The toolchain is one bundle downloaded by URL. The workflow checks the bundle's sha256, then the sha256 of the compiler and of antt inside it, and stops on any mismatch. The bundle's hash is also written into each package's manifest, so anyone can see which toolchain proved it.
