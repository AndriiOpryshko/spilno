# Privacy policy of spilno

Last updated: 2026-12-27.

spilno is an app for the board of a housing association (ОСББ). This copy is run by its author for one allowed Google
account; nobody else can sign in.

## What spilno gets from Google

- **Sign-in** (`openid`, `email`): your email address and the identifier of your Google account, to recognise you.
- **Google Drive** (`drive.file`): only the files and the folder `spilno` that spilno itself created. It cannot see
  anything else on your Drive.

## What goes to Google Gemini

When you press «Заповнити з документа», spilno sends that one file to the Gemini API of Google, which reads it and
returns the values for the card. Nothing is sent without the press, and with no Gemini key set the button is off.
spilno is meant to run on the paid tier: there Google does not use the file or the answer to improve its products, and
keeps them for 55 days to detect abuse ([terms](https://aistudio.google.com/docs/terms),
[usage policies](https://aistudio.google.com/docs/usage-policies)).

## What it is used for

Only to sign you in and to store, show and download the association's documents. The data is not sold, not used for
advertising and not used to train AI models.

## Where it is kept

- Documents: in the folder `spilno` on the connected Google Drive.
- Your email, the board's names and terms, cases and protocol drafts: in the database of the server spilno runs on.
- What Gemini read in a document, and the card you saved: in the same database.
- The key Google issues for access to Drive: in the same database, encrypted.

## Who it is shared with

Nobody except Google, whose services keep the files, sign you in and, when you ask, read a document.

## How to stop it

Remove spilno's access at <https://myaccount.google.com/connections>: it can no longer reach your Drive. The files stay
on your Drive, and you can delete them there. To delete the data in the database, or to ask a question, open an issue at
<https://github.com/AndriiOpryshko/spilno/issues> without personal details.
