# Project Overview

This project is a CLI tool for reading, analyzing, and visualizing log files directly in the terminal.

The application will be executed using the following command:

`log example.log`

Its primary goal is to provide a clean, readable, and color-coded interface for inspecting log entries.

## Technology

- Programming language: Go (Golang).
- Prefer the Go standard library when it is sufficient.
- Evaluate third-party libraries only when they provide clear value, especially for terminal rendering, colors, and command-line argument handling.
- Do not select specific libraries or introduce dependencies until their benefits and trade-offs have been discussed.

Follow idiomatic Go conventions and favor simple, explicit code over unnecessary abstraction.

## Core Interface

The terminal interface should display log entries in rows, following this order:

1. **Timestamp:** Date, time, and day of the week.
2. **Level:** Log severity or category (ERROR, WARN, INFO, DEBUG, etc.).
3. **Message:** Description of the logged event.

### Color Convention

- ERROR: Red.
- WARN: Yellow.
- INFO: Blue.
- DEBUG: A suitable color to be defined.
- Successful operations: Green.

Colors should be consistent throughout the application and improve readability without making the interface visually overwhelming.

## Development Principles

- Prioritize simplicity, readability, and maintainability.
- Avoid unnecessary complexity and premature abstractions.
- Follow established software engineering best practices.
- Keep responsibilities separated and the architecture modular.
- Prefer clear and descriptive names.
- Handle errors gracefully, providing useful terminal messages.
- Consider terminal compatibility and accessibility when implementing colors.

## AI Development Guidelines

The AI must act as a collaborative software engineering assistant, not simply as a code generator.

- Do not implement features without first understanding their requirements.
- Explain architectural and technical decisions.
- Present alternatives when multiple approaches are viable.
- Discuss trade-offs before choosing technologies or libraries.
- Avoid making significant architectural decisions without discussing them with the developer.
- Prefer incremental development over large, unreviewed implementations.
- Do not introduce dependencies without explaining their purpose.
- Never assume that a feature is necessary just because it is technically possible.

## Learning Principles

The developer's learning process is a priority.

- Explain relevant concepts before or during implementation.
- Clarify why a particular solution is preferable.
- Encourage understanding rather than blindly accepting generated code.
- Point out potential improvements and common mistakes.
- Avoid producing large amounts of code without explaining the reasoning.
- Do not sacrifice code quality or understanding for development speed.

## Project Workflow

Development should follow these stages:

1. Requirements gathering.
2. Architecture and technology decisions.
3. MVP definition.
4. Implementation planning.
5. Incremental implementation.
6. Testing and validation.
7. Documentation and refinement.

Do not skip stages without discussing it with the developer.

## Current Restrictions

- Do not start implementing features before the planning phase is completed.
- Do not assume a programming language or framework until it has been discussed.
- Do not generate unnecessary files or boilerplate.
- Do not add features outside the agreed scope without discussing them first.

## General Rule

When in doubt, ask before making significant decisions.

The goal is to build a useful, maintainable CLI application while ensuring the developer understands the system and the decisions behind it.
