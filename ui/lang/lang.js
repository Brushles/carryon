'use strict';
// Polish and English are in each page's i18n.js. Every other language has a file here that calls
// addLanguage with the texts both pages share and those of one page. Whatever is missing shows in English.
const LANGUAGES = { en: 'English', pl: 'Polski' };
function addLanguage(code, name, forms, { both, steam, epic }) {
  const own = STORE === 'steam' ? steam : epic;
  LANGUAGES[code] = name;
  plural[code] = forms;
  TEXT[code] = { ...TEXT.en, ...both, ...own, err: { ...TEXT.en.err, ...both.err, ...own.err } };
}
