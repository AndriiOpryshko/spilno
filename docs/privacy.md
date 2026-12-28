# Privacy policy of spilno

Last updated: 2026-12-28.

spilno is an app for the board of a housing association (ОСББ). Whoever installs a copy runs it: one copy serves one
association, and its admin is the Google account named at installation. The admin and the people on the current roster
(the board and the ревізор) can sign in; nobody else can.

## What spilno gets from Google

- **Sign-in** (`openid`, `email`): your email address and the identifier of your Google account, to recognise you.
- **Google Drive** (`drive.file`): only the files and the folder `spilno` that spilno itself created. It cannot see
  anything else on your Drive.

## What goes to Google Gemini

When you press «Заповнити з документа», spilno sends that one file to the Gemini API of Google, which reads it and
returns the values for the card.

When you press «Запропонувати текст» on an item of a protocol, spilno sends to the same API:

- the files of all documents linked to that item, whole, and the values on their cards, including the ЄДРПОУ;
- the name of the item, «Ваш опис» and the texts already written in it;
- the date of the meeting;
- the sample you picked, or all samples of your association when you leave the choice to the model, each with its
  name, texts, note, areas, and the number and date of the document the areas come from (not that document's file);
- when you press «Оновити пропозицію», also the earlier proposal, your answers and what you asked to change.

When you make samples or a layout from an example with text (`.docx`, PDF or pasted), spilno takes the text out without
Google and puts variables in place of the names, companies, sums, dates, numbers, codes, addresses, apartment numbers,
phones, emails, links and bank accounts it recognises. It shows you the text in fields you can edit. «Скласти зразки із
цього тексту» sends exactly what stands in those fields at that moment, also anything you typed or put back, with
spilno's instruction to the model. spilno adds no file name and no other data of the association. It recognises these
things by their form, so it may miss an unusual name or anything written another way: read the text before you press.
Taking out the text stores nothing and sends nothing to Google.

A scan or a photo (a PDF without text too) cannot be cleaned first: the whole file, with names, signatures and sums, goes
to the Gemini API, without its file name. The screen says so and sends it only after a separate press each time.

A sample you save keeps its texts as you left them: names or sums you confirmed in it go to Gemini with it when a
proposal uses it.

These requests, proposals and readings share one limit of 100 in 24 hours.

The names of the board, other items and other documents are not sent, unless they stand in one of the above; of a
sample's basis document only its number and date go. Do not link
a document with data of co-owners, such as a bank statement, to an item you ask a text for.

Nothing is sent without the press, and with no Gemini key set these buttons are off:
the admin of an installation turns this off by leaving `GEMINI_API_KEY` empty and deploying again.
spilno has to run with a key of a paid project, and it cannot check that itself: ask the admin of your installation.
On the paid tier Google does not use what is sent or the answer to improve its products, and
keeps them for 55 days to detect abuse ([terms](https://aistudio.google.com/docs/terms),
[usage policies](https://aistudio.google.com/docs/usage-policies)). With an unpaid key Google may
use them to improve its products.

## What it is used for

Only to sign you in, to store, show and download the association's documents, to read one, and to make samples from an example or propose the texts of a protocol item when you ask. The data is
not sold and not used for advertising. It is not used to train AI models, as long as the Gemini key is of a paid project
(see above).

## Where it is kept

- Documents: in the folder `spilno` on the connected Google Drive.
- The original file of an example, whole, with its names and sums, unless you untick keeping it before saving (a pasted
  text is not kept): in `spilno/Зразки` on the same Drive. It goes to the Drive's trash when no sample or layout names it
  any more: you removed it from them, deleted them or kept another file in its place.
- The PDF of a protocol: in its own folder under `spilno/Протоколи` on the same Drive, also after it became void. It holds
  the names of the board and the association's code, address, phone, mail and bank account.
- The text as printed on each PDF, and who voted how and when: in the database of the server spilno runs on.
- Your email, the board's names and terms, cases and protocol drafts: in the database of the server spilno runs on.
- What Gemini read in a document or proposed for a protocol, the card and texts you saved, your samples and layouts: in the same database.
- The association's phone, mail and bank account, its fund and the fund's account, and the managing company with its
  code and monthly fee: in the same database. These entries are not sent to Gemini and are not written to
  logs; Google gets the phone, mail and bank account of the association only inside the PDF of a protocol on your Drive. The contract and addendum they point to are documents like any other: files on the Drive.
- The key Google issues for access to Drive: in the same database, encrypted.
- When the web server cannot reach the program, its error log records the request's address without the query string, so
  without search text or a sign-in code.
- When the board or the admin changes the Drive account, spilno copies every document, protocol PDFs included, through its server to the folder
  `spilno` of the new account; the server does not keep a copy. Until the move ends, the database holds the encrypted
  access keys of **both** accounts and both addresses. The files **stay in the old account**: spilno deletes nothing
  there, and keeps its address to say so, and, for a file left behind, the address of the account it stayed in. After a cancel, the copies already made **stay in the new account**. Remove
  them by hand on Drive.

## History of changes

«Налаштування» → «Історія» shows the board, the ревізор and the admin who changed what, and when. It holds the name and
email of the person who made a change, and the **old and new values** in full:

- the association's name, ЄДРПОУ, address, phone, mail, IBAN and bank;
- the fund with its account, and the managing company with its code and fee;
- the connected Google Drive account's address, and the account a move was started to or cancelled for (never a key or token);
- protocol settings, decision templates and layouts, with the file name of an original kept beside one;
- names, sign-in emails, positions and terms of the board roster;
- file names and card values of documents, also of **deleted** ones (the files go to your Drive's trash, which Google empties after 30 days).

Correcting a value does not erase the old one from the history.

The history shows 3 years. Older records kept only for the history are deleted from the database; an expired one stays
there, unseen, until the next recorded change or restart of the program. Versions of the board roster, the protocol
settings and document cards, and the record of uploads, are the program's own data: after 3 years they are hidden from
the history but **stay in the database**. Copies of the database the admin makes keep old values until the copies are deleted.

## Who it is shared with

Nobody except Google, whose services keep the files, sign you in and, when you ask, read a document, make samples or propose a text.

## How to stop it

Remove spilno's access at <https://myaccount.google.com/connections> (after a change of account, for each of the two):
it can no longer reach your Drive. After a move is cancelled too, spilno deletes its token for the new account, but the
access must be removed there by hand. The files stay
on your Drive, and you can delete them there. To delete the data in the database, ask the admin of your installation: the data
is on their server. Questions about the program itself go to <https://github.com/AndriiOpryshko/spilno/issues>, without
personal details.
