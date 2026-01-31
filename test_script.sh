# Тест встроенных команд и пайплайна
echo === Test 1: pwd ===
pwd
echo === Test 2: echo ===
echo hello world
echo === Test 3: pipeline ===
echo foo bar | cat
echo === Test 4: AND ===
true && echo AND_works
echo === Test 5: OR ===
false || echo OR_works
echo === Test 6: env var ===
echo HOME=$HOME
echo === Test 7: redirect ===
echo redirect_test > /tmp/shell_test_out.txt
cat < /tmp/shell_test_out.txt
echo === Done ===
