# Shell Script Best Practices

## Structure and Organization

- **Use main() function**: Call `main "$@"` at the end of the script
- **Function-based logic**: Put all logic-related code in functions
- **Extract complex commands**: Create functions instead of using complex commands with pipes in `$(...)` expressions or conditional statements
- **Global configuration**: Define at the top of the file:
  - Database DSNs
  - File paths used throughout the script
  - Other configuration constants

## Variable Conventions

- **Global variables**: Use `UPPERCASE` naming
- **Local variables**: Use `lower_snake_case` naming  
- **Declare, then assign**: For expressions that could fail do not initialize local var on same like as declaration.
- **Local scope**: Always declare function variables as `local`
- **String interpolation**: Use `"${var}"` syntax instead of `"$var"`
  - Exception: Special variables like `$@`, `$1`, `$#` (unless ambiguity requires braces)

## Error Handling

- **Avoid `set -e`**: Prevents error messages from being displayed
- **Proactive error checking**: Validate conditions before making changes
- **Error recovery**: When pre-validation isn't possible, revert changes on error
- **Clear error messages**: Provide detailed error information before exiting
- **Command substitution errors**: For functions called in `$(...)` that cannot output errors to screen, log errors to `/tmp/$0-error.log` and output log contents when errors occur

## Code Quality

- **Clean whitespace**: Omit trailing spaces when generating/updating blank lines
- **Local variable spacing**: After `local` statements, use clean blank lines (`\n\n`) without indenting whitespace (`\n\t\n` or `\n   \n`)
- **Line length**: Wrap lines exceeding 80 characters using trailing `\` character
- **Pipeline wrapping**: Wrap lines with pipes on the pipe character, with `|` as the first character after the indent on continuation lines
- **Quoted strings**: Do not wrap lines inside quoted strings; use string concatenation, multiple echo statements, or other appropriate approaches instead
- **Avoid accidental concatenation**: Ensure no unintended string concatenation through adjacency; use explicit concatenation operators
- **Command parameter wrapping**: For long commands with parameters inside strings, break at logical parameter boundaries rather than arbitrary line limits
- **Long string handling**: For strings exceeding 120 characters, use `printf "%s %s..." \ "first part" \ "second part" ...` or allow functions to accept multiple string parameters for concatenation
