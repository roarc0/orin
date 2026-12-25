# Local Agent evaluation

Run `just evaluate` with Docker and the shared `gemma-4-12b-it` server already available at `http://127.0.0.1:7342/v1`. The command starts an isolated PostgreSQL container, runs migrations, submits three fixed exercises through the job worker and removes the database on exit. Only the test account and synthetic fixtures are used. No personal deck or web search is involved. Allow several minutes.

## Sample run on 25 December 2026

| Exercise | Time | Cards | Repeated prompts | Apparent leaks | Review |
| --- | ---: | ---: | ---: | ---: | --- |
| Seasons lesson | 83 s | 6 | 0 | 0 | 6 with source references |
| English to Italian | 53 s | 6 | 0 | 0 | 6 of 6 first lines matched |
| English to Hebrew | 58 s | 6 | 0 | 0 | 5 of 6 first lines matched |

The lesson is a short paraphrase of [OpenStax Astronomy 2e, The Seasons](https://openstax.org/books/astronomy-2e/pages/4-2-the-seasons). The answers covered the six requested facts across the set. Two prompts merit editing. Specify that the 23.5° tilt is measured from the perpendicular to the orbital plane. Ask about energy per unit area instead of suggesting that direct rays produce more heat.

All twelve primary translations were acceptable on review. The unmatched answer used קוראים לי instead of שמי for “My name is…”. The Italian good-night example would sound more natural with “sogni d’oro”. An earlier run produced questionable transliterated examples. After prompting for examples in the target writing system, the second mixed-script set used that script for all six examples.

## Interpreting a pass

The test requires six cards per job, distinct normalized prompts, no obvious answer leaks and a source on every lesson card. It checks the expected script on the mixed-language exercise. A leak check looks for the first answer line inside the cue, a translation arrow or the target script on an English cue.

The log reports exact reference matches separately so valid alternatives can be reviewed. Check each answer, example and citation against the input. A reference number alone cannot establish that the text supports a claim. Paraphrased duplicates and indirect hints can pass. This small sample does not estimate accuracy on other subjects.
