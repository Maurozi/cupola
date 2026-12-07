# UI and UX design rules

Follow these rules for all UI, UX, copy, and styling work in this project.

## Borders and surfaces

- Never add borders (`border`, `border-*`, CSS `border`, or `outline` used as a frame) around divs, cards, containers, buttons, inputs, or tags, unless specifically instructed otherwise.
- Separate surfaces using background tone hierarchy instead (for example `#0b0b0c` page background, `#111113` cards, `#141417` toolbars, and `#18181c` nested controls).

## Copy and punctuation

- Never use `&` anywhere in UI copy, headings, labels, buttons, or descriptions. Always write `and` instead.
- Never use full caps (`uppercase` CSS class, `text-transform: uppercase`, or ALL CAPS text) anywhere in UI copy, headings, labels, or tags.
- Use sentence case everywhere. Only capitalize the first word of a sentence, heading, or label, plus proper nouns (for example `World of Tanks`, `Twitch`, `EU`).
- Never use title case (for example write `Live now and ending soon`, not `Live Now & Ending Soon`; write `Events, markets and Twitch drops`, not `Events, Markets & Twitch Drops`).

## Control sizing

Use one consistent default size across all buttons, filters, selects, and text inputs:

- **Default controls (buttons, `<select>`, `<input>`):** `h-7 px-2.5 rounded-lg text-[11px]` with `inline-flex items-center` for buttons and links.
- **Icon-only buttons:** `w-7 h-7 rounded-lg inline-flex items-center justify-center`.
- **Segmented control groups (nav tabs, steppers):** outer container `h-7 p-0.5 rounded-lg inline-flex items-center`; inner buttons `h-6 px-2.5 rounded-md text-[11px]` (or `w-6 h-6` for icon buttons).
- **Full-width drawer or modal actions:** `h-8 px-3 rounded-lg text-[11px] font-semibold inline-flex items-center justify-center`.

## Text colors

Use a strict three-tier text color hierarchy so every view feels consistent:

- **Primary (`text-white`):** Headings, titles, primary metric values, and active/selected states.
- **Secondary (`text-zinc-200`):** Body copy, controls (buttons, `<select>`, `<input>`), and standard values.
- **Muted (`text-zinc-400`):** Labels, captions, descriptions, metadata, footers, and inactive tabs (with `text-zinc-600` reserved for out-of-month calendar dates).
- Do not mix `text-zinc-100`, `text-zinc-300`, `text-zinc-500`, or `text-garage-muted` for these roles.
