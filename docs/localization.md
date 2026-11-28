# Localization

English is the canonical language for source code and database fallback names.
User-facing text is rendered in English or German from the JSON catalogs in
`internal/i18n/locales`.

## The three kinds of text

1. **Fixed interface text** uses a semantic message key in a template:

   ```gotemplate
   {{ t "activity.add_new" }}
   ```

   Add the same key to `en.json` and `de.json`. Message keys are identifiers;
   changing the English wording does not require changing templates.

2. **Controlled database vocabulary** keeps a stable code and an English
   fallback name in the database. Products are translated with both values:

   ```gotemplate
   {{ dbt "product" .Code .Name }}
   ```

   This looks up `product.<code>`. If a new product has no catalog entry yet,
   its English database name is displayed instead of a broken key.

3. **Free-form content** such as user comments is displayed as entered. It is
   content, not interface vocabulary, and should not be silently translated.

## Language selection

The server chooses a language in this order:

1. `?lang=en` or `?lang=de` and saves it in a cookie;
2. the saved language cookie;
3. the browser's `Accept-Language` header;
4. English.

Translation is request-scoped. Do not store the active language in a package
global: simultaneous requests may use different languages.

## Adding a database-backed label

- Choose a stable, English machine code. Do not use the display name as an ID.
- Store an English name as a readable fallback.
- Add `domain.code` entries to both catalogs.
- Render with `dbt`, keeping submitted form values as the untranslated code.

Translations belong in the application catalogs while the vocabulary is
deployed with the application. If non-developers later need to edit products
and translations independently, introduce a table such as
`product_translations(product_id, language, name)` and retain the same fallback
rule. Do not add `name_en`, `name_de`, and similar columns to `products`; that
schema becomes awkward as languages are added.

## Email language

Invoices created in the web app use the language of the current request. If
emails are later sent asynchronously, persist a preferred language on the user
record and pass that preference to the email renderer.

The current batch email command has no persisted user preference yet. Set
`BELLEVUE__DEFAULT_LANGUAGE=en` or `BELLEVUE__DEFAULT_LANGUAGE=de` for that
process; it falls back to English.
