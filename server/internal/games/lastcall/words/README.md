# Word lists

The dictionaries the Word Scramble challenge checks against: one lowercase
word per line, sorted, 3 to 8 letters, plain a to z. Accents are folded away
(`été` is `ete`) because the letter pool has none.

| File     | Made from                                             | Licence |
| -------- | ----------------------------------------------------- | ------- |
| `en.txt` | npm `word-list` 4.1.0, (c) Sindre Sorhus              | MIT     |
| `fr.txt` | npm `an-array-of-french-words` 2.0.0, (c) Zeke Sikelianos | MIT |

Both packages derive from the Letterpress word lists (github.com/atebits/Words).
A few slurs were taken out of the French list; the English package ships
without them.

## MIT License

Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)
Copyright (c) 2016 Zeke Sikelianos <zeke@sikelianos.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
