\ uc-forth Control Flow Tests — IF/THEN/ELSE, DO/LOOP, BEGIN/UNTIL
\ Uses T{ -> }T format (requires harness.fth)

RESET-TESTS

\ --- IF / THEN ---

: TEST-IF1 0 IF 1 ELSE 2 THEN ;
T{ TEST-IF1 -> 2 }T

: TEST-IF2 -1 IF 1 ELSE 2 THEN ;
T{ TEST-IF2 -> 1 }T

: TEST-IF3 42 IF 1 ELSE 2 THEN ;
T{ TEST-IF3 -> 1 }T

\ --- IF without ELSE ---

: TEST-IF4 DUP 0> IF DUP + THEN ;
T{ 5 TEST-IF4 -> 10 }T
T{ -1 TEST-IF4 -> -1 }T
T{ 0 TEST-IF4 -> 0 }T

\ --- Nested IF ---

: SIGN DUP 0> IF DROP 1 ELSE 0< IF -1 ELSE 0 THEN THEN ;
T{ 5 SIGN -> 1 }T
T{ -5 SIGN -> -1 }T
T{ 0 SIGN -> 0 }T

\ --- ABS via IF ---

: MY-ABS DUP 0< IF NEGATE THEN ;
T{ -5 MY-ABS -> 5 }T
T{ 5 MY-ABS -> 5 }T
T{ 0 MY-ABS -> 0 }T

\ --- DO / LOOP ---

: COUNT-UP 0 5 0 DO 1+ LOOP ;
T{ COUNT-UP -> 5 }T

: SUM-5 0 6 1 DO I + LOOP ;
T{ SUM-5 -> 15 }T

\ SUM-TO: ( n -- sum ) sum 1..n
: SUM-TO 0 SWAP 1+ 1 DO I + LOOP ;
T{ 5 SUM-TO -> 15 }T

\ --- DO / +LOOP ---

: COUNT-BY-2 0 10 0 DO I + 2 +LOOP ;
T{ COUNT-BY-2 -> 20 }T

\ --- BEGIN / UNTIL ---

\ COUNT-DOWN: decrement from 5 to 0, leave final value
: COUNT-DOWN 5 BEGIN 1 - DUP 0= UNTIL ;
T{ COUNT-DOWN -> 0 }T

\ --- BEGIN / WHILE / REPEAT ---

: GCD BEGIN DUP WHILE TUCK MOD REPEAT DROP ;
T{ 15 10 GCD -> 5 }T
T{ 12 8 GCD -> 4 }T
T{ 7 1 GCD -> 1 }T

\ --- Nested Loops ---

: NESTED 0 3 0 DO 3 0 DO 1+ LOOP LOOP ;
T{ NESTED -> 9 }T

.RESULTS
