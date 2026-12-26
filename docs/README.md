# Documentation

This directory contains the documentation for the `gocfl` project.

## Guides

- [Quickstart Guide](quickstart.md) - A step-by-step guide to common operations.
- [Repository Facade Guide](repository_facade.md) - High-level OCFL repository client facade (inspired by ocfl-java).
- [Caching & Indexing Guide](caching_and_indexing.md) - High-performance Otter (S3-FIFO) in-memory & Redis inventory caching and SQL metadata indexing.
- [Concurrency & Locking Guide](locking.md) - Concurrency control, distributed SQL & Redis locking, and clustering support.
- [Custom Extensions Guide](custom_extensions.md) - Learn how to create your own OCFL extensions.
- [Extension Defaults, InitConfig & Autoconfig](../pkg/ocfl/extension/docs/INITCONFIG_AUTOCONFIG.md) - Embedded `data/defaults/`, `InitializableConfig`, `Autoconfigurable`, and structured diagnostic notices.

## OCFL Specification

- [OCFL Specification 1.1](../pkg/ocfl/version/ocfl_spec_1.1.md)

## Component Documentation

Detailed documentation for the various components of the `gocfl` library:

- [Storage Root Documentation](../pkg/ocfl/storageroot/docs/README.md)
- [Object Documentation](../pkg/ocfl/object/docs/)
- [Inventory Documentation](../pkg/ocfl/inventory/docs/)
- [Extension Documentation](../pkg/ocfl/extension/docs/)

## Examples

- [Code Examples](../examples/README.md) - Fully runnable examples demonstrating specific use cases.
