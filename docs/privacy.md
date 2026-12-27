# Privacy policy of spilno

Last updated: 2026-12-27.

spilno is an app for the board of a housing association (ОСББ). Whoever installs a copy runs it: one copy serves one
association, and its admin is the Google account named at installation. The admin and the people on the current roster
(the board and the ревізор) can sign in; nobody else can.

## What spilno gets from Google

- **Sign-in** (`openid`, `email`): your email address and the identifier of your Google account, to recognise you.
- **Google Drive** (`drive.file`): only the files and the folder `spilno` that spilno itself created. It cannot see
  anything else on your Drive.

## What it is used for

Only to sign you in and to store, show and download the association's documents. The data is not sold, not used for
advertising and not used to train AI models.

## Where it is kept

- Documents: in the folder `spilno` on the connected Google Drive.
- Your email, the board's names and terms, cases and protocol drafts: in the database of the server spilno runs on.
- The key Google issues for access to Drive: in the same database, encrypted.

## Who it is shared with

Nobody except Google, whose services keep the files and sign you in.

## How to stop it

Remove spilno's access at <https://myaccount.google.com/connections>: it can no longer reach your Drive. The files stay
on your Drive, and you can delete them there. To delete the data in the database, ask the admin of your installation: the data
is on their server. Questions about the program itself go to <https://github.com/AndriiOpryshko/spilno/issues>, without
personal details.
