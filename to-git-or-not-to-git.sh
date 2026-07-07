#!/bin/bash
sqlite3 -noheader superhero "SELECT name, power, gender FROM superhero WHERE id = 170;" 2>/dev/null | tr '|' '\n'
