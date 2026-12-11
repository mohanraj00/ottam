# Security boundary

The repository has no source code yet. This page gives the planned boundary. It changes with the first release.

## Inputs

Ottam reads a declaration, the state of a user and each event. It treats each one as data. It never loads or runs code from an input. It refuses an input that is not valid, with a reason code. It never uses a default in place of a missing value.

A response, a form, a document, an import and a model can only propose a fact. A fact goes into the state only through the admission gate. A step ID from a model is data, and vazhi checks it against the ranked list.

Each network connection that carries data of a user passes the disclosure gate. The gate refuses a field that the function did not declare.

## What the application must do

- Decide the admission of each fact. Ottam does not check that a fact is true.
- Check the actor and the tenant of each incoming action.
- Declare each field that a function sends, and each use of the data that needs the agreement of the user.
- Tell the user, in a prominent place, what it shares and what it uses.
- Own access control, tenant isolation, deletion and residency for each store. A receipt has data of the user.
- Keep credentials out of the declaration, the state, the receipts, the logs and the telemetry.

## Reporting

Use neutral data when you report a problem. For a possible vulnerability, use GitHub private vulnerability reporting. Do not post sensitive payloads or exploit details in a public issue. No response time is promised.
