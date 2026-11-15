; Echo: repeats every key you type until you press Enter.
        .ORIG x3000
        LEA   R0, PROMPT
        PUTS
LOOP    GETC                  ; waits for a key, R0 = key
        OUT
        LD    R1, NEG_NL
        ADD   R1, R0, R1      ; zero when the key was Enter
        BRnp  LOOP
        HALT
NEG_NL  .FILL #-10
PROMPT  .STRINGZ "Type something and press Enter: "
        .END
