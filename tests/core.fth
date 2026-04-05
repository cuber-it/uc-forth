\ uc-forth Core Tests — Stack operations, arithmetic, comparisons
\ Uses T{ -> }T format (requires harness.fth)

\ --- Stack Operations ---

T{ 1 -> 1 }T
T{ 1 2 -> 1 2 }T
T{ 1 DUP -> 1 1 }T
T{ 1 2 DROP -> 1 }T
T{ 1 2 SWAP -> 2 1 }T
T{ 1 2 OVER -> 1 2 1 }T
T{ 1 2 3 ROT -> 2 3 1 }T
T{ 1 2 NIP -> 2 }T
T{ 1 2 TUCK -> 2 1 2 }T
T{ 1 2 2DUP -> 1 2 1 2 }T
T{ 1 2 2DROP -> }T
T{ DEPTH -> 0 }T
T{ 1 2 3 DEPTH -> 1 2 3 3 }T
T{ 1 2 3 DROP DROP DROP DEPTH -> 0 }T

\ --- Arithmetic ---

T{ 1 2 + -> 3 }T
T{ 3 4 + -> 7 }T
T{ 0 0 + -> 0 }T
T{ -1 1 + -> 0 }T
T{ -1 -1 + -> -2 }T
T{ 100 50 - -> 50 }T
T{ 0 1 - -> -1 }T
T{ 3 4 * -> 12 }T
T{ -3 4 * -> -12 }T
T{ 0 100 * -> 0 }T
T{ 10 3 /MOD -> 1 3 }T
T{ 7 2 /MOD -> 1 3 }T
T{ 10 2 / -> 5 }T
T{ 7 2 / -> 3 }T
T{ 10 3 MOD -> 1 }T
T{ 1 NEGATE -> -1 }T
T{ -1 NEGATE -> 1 }T
T{ 0 NEGATE -> 0 }T
T{ -5 ABS -> 5 }T
T{ 5 ABS -> 5 }T
T{ 0 ABS -> 0 }T
T{ 3 7 MIN -> 3 }T
T{ 7 3 MIN -> 3 }T
T{ 3 7 MAX -> 7 }T
T{ 7 3 MAX -> 7 }T
T{ 5 1+ -> 6 }T
T{ 5 1- -> 4 }T
T{ 5 2* -> 10 }T
T{ 10 2/ -> 5 }T

\ --- Comparisons ---

T{ 1 1 = -> -1 }T
T{ 1 2 = -> 0 }T
T{ 1 2 < -> -1 }T
T{ 2 1 < -> 0 }T
T{ 2 1 > -> -1 }T
T{ 1 2 > -> 0 }T
T{ 0 0= -> -1 }T
T{ 1 0= -> 0 }T
T{ -1 0= -> 0 }T
T{ 0 0< -> 0 }T
T{ -1 0< -> -1 }T
T{ 1 0< -> 0 }T
T{ 1 0> -> -1 }T
T{ 0 0> -> 0 }T
T{ -1 0> -> 0 }T
T{ 1 2 <> -> -1 }T
T{ 1 1 <> -> 0 }T
T{ 3 5 <= -> -1 }T
T{ 5 5 <= -> -1 }T
T{ 6 5 <= -> 0 }T
T{ 5 3 >= -> -1 }T
T{ 5 5 >= -> -1 }T
T{ 3 5 >= -> 0 }T

\ --- Boolean ---

T{ TRUE -> -1 }T
T{ FALSE -> 0 }T
T{ -1 NOT -> 0 }T
T{ 0 NOT -> -1 }T

\ --- Bitwise ---

T{ 1 2 AND -> 0 }T
T{ 3 1 AND -> 1 }T
T{ 1 2 OR -> 3 }T
T{ 5 3 XOR -> 6 }T

.RESULTS
