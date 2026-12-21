# TASHA

**Tasha** is a tool for creating player characters for Wizards of the Coast's *Dungeons & Dragons (2024)* tabletop RPG game.

### Supported rulebooks

Below is a list of incorporated rulebooks (more may be added as they become available).

  * [Player's Handbook 2024](https://www.amazon.com/Dungeons-Dragons-Players-Handbook-Rulebook/dp/0786969512/ref=sr_1_1?crid=Q5CVDF9LEKCR&dib=eyJ2IjoiMSJ9.KggBZNS4k50B6gIGZykwyAllHlDPYc0OKbcSPRUnOeaf7xarl1Qh75B-svm690jDc5Ubb8NE7-FQlF93zPqJ4nzpY9hKrLipiAh3VdIXeklwDRgL2xhQ4qlb6L5frqXVCqZ5F1owxNa8HJ0u-NuittVd-wUBE2oeEdJ71qed1yNp4NM-Xmo6BZeInTeROhQtepObqQHkIYTsFvWXlIEA_iVEtS8JKbZkLz0AxGnJY9U.zsuk-fEv2n0ZfuKE8fzhKVaVLpChNEwjNZm2S8lZZIk&dib_tag=se&keywords=players%2Bhandbook%2B5e%2B2024&qid=1727028562&sprefix=players%2Caps%2C149&sr=8-1&th=1)

## Usage

Create a new character using the following command. 

```
# basic format to create a new character
tasha create <CHARACTER_NAME>

# example creating the most notorious halfing outlaw... EVARRR!
tasha create Tyson Hammerfoot
```

This command prompts the user to select the typical aspects of a typical D&D character: species, gender, class, ability scores, etc. The final result will be compiled, and the user will be given the option to export the data to a JSON file. Note that your saved characters will be saved under <CHARACTER_NAME> in all lowercase, with the .json file extension appended. Spaces will be replaced with "_".
