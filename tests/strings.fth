\ uc-forth String Tests — S", S., S+, S=, SLEN
\ Uses T{ -> }T format (requires harness.fth)

RESET-TESTS

\ --- String Length ---

T{ S" hello" SLEN -> 5 }T
T{ S" " SLEN -> 0 }T
T{ S" abc" SLEN -> 3 }T

\ --- String Equality ---

T{ S" hello" S" hello" S= -> -1 }T
T{ S" hello" S" world" S= -> 0 }T
T{ S" " S" " S= -> -1 }T
T{ S" a" S" b" S= -> 0 }T

\ --- String Concatenation ---

T{ S" hello" S" world" S+ S" helloworld" S= -> -1 }T
T{ S" " S" abc" S+ S" abc" S= -> -1 }T
T{ S" abc" S" " S+ S" abc" S= -> -1 }T

\ --- Number to String ---

T{ 42 >STR S" 42" S= -> -1 }T
T{ 0 >STR S" 0" S= -> -1 }T
T{ -1 >STR S" -1" S= -> -1 }T

\ --- String to Number ---

T{ S" 42" STR> -> 42 }T
T{ S" 0" STR> -> 0 }T
T{ S" -5" STR> -> -5 }T

.RESULTS
