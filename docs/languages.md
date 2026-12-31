# Languages of the page

German is the language of the source. The other languages translate the German texts as they appear on the page, so the code stays in one language. Today, the seven of the Unraid plugin: German, English, Spanish, French, Italian, Dutch and Chinese.

## Which language is shown

The choice under Settings → Interface, kept in the browser. "Like the browser" (the default) takes the language of the browser if the page has it, else English. The dashboard tile follows the same choice.

## How it works

| File | What it does |
|---|---|
| `web/i18n/i18n.js` | picks the language and translates text nodes and the attributes `title`, `aria-label`, `placeholder`, also those added later, and `confirm`/`alert` |
| `web/i18n/<lang>.js` | the dictionary: German text to translation |

- A key is the whole text of one element, with runs of spaces as one space. A sentence split by `<b>` or `<a>` is several keys.
- A text with variable parts is a pattern: `"ab {0} %": "from {0} %"`. What stands in a placeholder is translated on its own too. Key and translation hold the same placeholders.
- Not translated: `script`, `style`, `code`, `textarea` and everything inside `data-no-i18n`.
- The parts taken from the Unraid plugin get the language through `window.UGREEN_NAS_LANG` and have their own texts.

## Adding

- **A text:** write it in German in the page and add it to every `web/i18n/<lang>.js`. A text without an entry shows in German. `go test ./web/` fails if a text of `en.js` is missing in another language.
- **A language:** add `web/i18n/<lang>.js`, list it in `LANGS` in `i18n.js`, and load it in `index.html` and `widget.html` before `i18n.js`. `go test ./web/` checks placeholders and script tags.
- **To check:** `make demo` and a browser set to that language.

## Not translated

Messages to Proxmox (mail) and what the command line prints keep their language.
