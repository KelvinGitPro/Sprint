#!/bin/bash
for f in $(ls -1ut | grep -v '^\.'); do
    [[ -d "$f" ]] && echo -n "$f/, " || echo -n "$f, "
done | sed 's/, $//'
