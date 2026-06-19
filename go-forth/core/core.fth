\ uc-forth Core Bootstrap
\ These words are defined in Forth, built from kernel primitives.

\ --- Stack (from DUP DROP SWAP >R R> DEPTH) ---
: OVER   ( a b -- a b a )     >R DUP R> SWAP ;
: ROT    ( a b c -- b c a )   >R SWAP R> SWAP ;
: NIP    ( a b -- b )         SWAP DROP ;
: TUCK   ( a b -- b a b )     SWAP OVER ;
: 2DUP   ( a b -- a b a b )   OVER OVER ;
: 2DROP  ( a b -- )           DROP DROP ;
: R@     ( -- a ) R> DUP >R ;

\ --- Comparison (from = < 0=) ---
: >        ( a b -- flag )    SWAP < ;
: 0<       ( a -- flag )      0 < ;
: 0>       ( a -- flag )      0 > ;
: <>       ( a b -- flag )    = 0= ;
: NOT      ( a -- flag )      0= ;

\ --- Control structures (from POSTPONE 0BRANCH BRANCH BODY-HERE BODY, BODY!) ---
: IF     ( -- addr )           POSTPONE 0BRANCH BODY-HERE 0 BODY, ; IMMEDIATE
: THEN   ( addr -- )           BODY-HERE SWAP BODY! ; IMMEDIATE
: ELSE   ( addr1 -- addr2 )   POSTPONE BRANCH BODY-HERE 0 BODY, SWAP BODY-HERE SWAP BODY! ; IMMEDIATE

: BEGIN  ( -- addr )           BODY-HERE ; IMMEDIATE
: UNTIL  ( addr -- )           POSTPONE 0BRANCH BODY, ; IMMEDIATE
: WHILE  ( addr -- addr addr2 ) POSTPONE 0BRANCH BODY-HERE 0 BODY, ; IMMEDIATE
: REPEAT ( addr addr2 -- )    SWAP POSTPONE BRANCH BODY, BODY-HERE SWAP BODY! ; IMMEDIATE

: DO     ( -- addr )           POSTPONE (DO) BODY-HERE ; IMMEDIATE
: LOOP   ( addr -- )           POSTPONE (LOOP) POSTPONE 0= POSTPONE 0BRANCH BODY, ; IMMEDIATE
: +LOOP  ( addr -- )           POSTPONE (+LOOP) POSTPONE 0= POSTPONE 0BRANCH BODY, ; IMMEDIATE

: I      ( -- n )              R@ ;

\ --- Stack (needs IF) ---
: ?DUP   ( a -- a a | 0 )    DUP IF DUP THEN ;

\ --- Arithmetic (from + - * /MOD) ---
: /        ( a b -- a/b )     /MOD NIP ;
: MOD      ( a b -- a%b )     /MOD DROP ;
: NEGATE   ( a -- -a )        0 SWAP - ;
: ABS      ( a -- |a| )       DUP 0< IF NEGATE THEN ;
: MIN      ( a b -- min )     2DUP > IF SWAP THEN DROP ;
: MAX      ( a b -- max )     2DUP < IF SWAP THEN DROP ;

\ --- Memory ---
: +!       ( n addr -- )      DUP @ ROT + SWAP ! ;

\ --- I/O (from EMIT) ---
: CR       ( -- )             10 EMIT ;
: SPACE    ( -- )             32 EMIT ;
: SPACES   ( n -- )           0 DO SPACE LOOP ;

\ --- Constants ---
: TRUE     ( -- -1 )          -1 ;
: FALSE    ( -- 0 )           0 ;

\ --- Convenience ---
: 1+  1 + ;
: 1-  1 - ;
: 2+  2 + ;
: 2-  2 - ;
: 2*  2 * ;
: 2/  2 / ;
: SQUARE  DUP * ;
: CUBE  DUP SQUARE * ;
: <=  > NOT ;
: >=  < NOT ;
: WITHIN  ( n lo hi -- flag )  OVER - >R - R> < ;
: .BOOL  IF ." true" ELSE ." false" THEN ;
: COUNTDOWN  ( n -- )  BEGIN DUP 0> WHILE DUP . 1- REPEAT DROP ;
: STARS  ( n -- )  0 DO 42 EMIT LOOP ;
