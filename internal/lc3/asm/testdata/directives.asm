; Data directives and number formats.
        .ORIG x4000
TEXT    .STRINGZ "Hello, LC-3!\n\t\"quoted\" \\ done"
SHORT   .STRINGZ "a"
SPACE   .BLKW 3
        .BLKW #1
NUMS    .FILL #-1
        .FILL #-32768
        .FILL #32767
        .FILL x7FFF
        .FILL 42
        .FILL #0
PTRS    .FILL TEXT
        .FILL SHORT
        .FILL PTRS
        .END
