# Ottam constitution

Version 5, 2027-01-02.

This document has authority over the specification.

## Purpose

Ottam is an application runner for nondeterministic applications. The name is the Tamil word for "run" or "flow". The owner of an application declares its parts, and ottam runs its loop. For each user, ottam takes each event and keeps the facts and the tasks. It links the facts to the UI, and it gets the next steps from vazhi.

A deterministic application has its control flow in code. An application with a language model in each turn has no such code. A response of a user can give facts, start a task or change the next step. Ottam gives that application one loop with fixed rules. Information about a user comes in through one gate, and it goes out through one gate. Each event that captures information about a user has a receipt. Each pass of the loop has a record, and a replay of a pass calls no model.

Ottam is the first part that starts in an application. It depends directly on other projects of the same owner, and it is the one project that connects them. Each of those projects stands alone and has its own goal. Ottam possibly has no goal apart from them.

### Consumers

- Developers of applications in which a model writes most responses, and in which the state of a user must be reproducible.
- Owners of an application. They write the declaration: the outcomes, the fact types, the functions, the views and the tunable values.
- People who use an application. Their data stays in their store, and the application declares each use of it outside that store.
- Operators. They run the server parts of an application: the relay to a cloud model, the server check and the count service.
- Test tools. A test replays the record of a pass and compares the result.

### The projects that ottam uses

| Project | Use |
|---|---|
| vazhi | The router. Vazhi ranks the next steps, and ottam uses it directly |
| aavanam | The store of a user, as a separate profile, and the store of an activated declaration |
| mugham | The components of the UI. Ottam owns the link between the facts and those components |
| entelos | The approval and the activation of each version of a declaration |
| koodam | The server parts on Kubernetes: the gateway to a cloud model and the count service |
| groundgate | The admission of facts from a document of a user, in a later release |
| nookku | The test of an application against its declaration, in a later release |

## Boundaries

Ottam owns these parts:

- the loop of one user, with its queue: one event for each pass;
- the reaction to each notification, the further notifications that the loop sets, and the run of each task;
- the format of the declaration and its check command;
- the admission gate, which is the one way in for information about a user;
- the disclosure gate, which is the one way out for information about a user;
- the link between the facts and the UI;
- the host, which starts first, commits each transition and does each effect;
- the context of each model call;
- the server check of a transaction, as an effect of the loop, and its record;
- the receipts and the replay.

An application owns these parts:

- the content of its declaration: the outcomes, the steps, the fact types, the functions, the views and the tunable values;
- the fields that each function can send, and the model of each function;
- its events and its applicability policy;
- its admission gates and the decision on each fact;
- the rule of each need and its task flows;
- the wording and the policy of each response and each notification;
- the acceptance of each version of its declaration.

Many tasks of a user can be open at the same time. A task is a script or a sub flow that vazhi ranks, and an application can use the two kinds together. An event can start other tasks.

Ottam runs the loop. It does not rank the steps, decide the admission of a fact, decide an approval or write a response. Vazhi ranks the steps. The application decides the admission of each fact. When a model writes a response, it writes it from the approved plan that ottam gives it. An application can also answer with fixed text and no model.

An incoming action has an effect only after two checks. The application checks the actor and the tenant, and vazhi checks that the step is possible.

Ottam uses vazhi by name. The core has one internal call point for the router. That call point is not a public contract, and ottam promises no second router.

The store of a user has one contract and three places:

- the device of the user;
- a server of the operator, with the permission of the user;
- a server for a firm.

The default place is the device. A store on a device has one live device. A user with two devices uses the server of the operator, and ottam merges no stores.

The store of a user has the facts, the tasks, the events, the notifications and each receipt of the loop. It also has the state of vazhi for that user and each decision receipt. These records never go into a store of shared knowledge of the application. The record of a server check stays in a separate store of the application on the server, for a set retention time. That store is outside aavanam. A document of a user stays in a separate groundgate store of the tenant. The controls for deletion, tenant access and residency apply at each place and to each of these stores. A browser with no install uses the server of the operator with the permission of the user. Without that permission, it keeps no data of a user after the session.

The public documents of ottam are the one public place that describes the tight integrations between the projects. An example of ottam can use each project that ottam depends on. Each other project keeps its generic interface.

These items are out of scope:

- a model runtime and an agent framework;
- a general workflow engine and a rule engine;
- a UI kit and a database engine;
- an identity provider and a payment service.

## Principles

1. **The core is a pure function.** The loop takes a state and an event, and it returns a transition: the changes, the receipts and a list of effects. The core calls nothing, and no model is in the core. The host commits each transition as one transaction, does the effects and keeps a record of each effect.
2. **One way in.** Information about a user becomes a fact only through the admission gate. A response, a form, a document, an import and a model can only propose. Information about a user is admitted only when the user supplies it. A model never admits a fact.
3. **One way out.** Each network connection that carries data of a user passes the disclosure gate, at each place of the store. A function declares each field that it sends. The gate refuses a field that is not declared.
4. **The promise to a user.** An application says clearly, in a prominent place, what it shares and what it uses, and it keeps that promise. No personally identifiable information goes to an external service or to a server unless the application indicated it sufficiently to the user. These rules apply:
    - A declared field of a request to a remote model is not a direct identifier. Examples are a name, an email address and a government number.
    - A document goes to a remote model only through a route with a contract of no retention.
    - For data with no such information, the statement names the retention time of the provider. With a key of the user, a notice says that the terms of that account apply.
    - A document with such information goes only for the extraction of its text, and only when the user agrees to submit it.
    - A function or an external server that a model can call returns no such information to the model.
    - The declaration names each use of the data that needs the agreement of the user, and the store keeps each agreement.
    - The application screens each chat message before a function or a remote call uses the text. The screen removes the identifiers that it finds. An application does not claim more than that.
    - A server of the operator processes a message or a fact of the user, new or saved, only with a permission of the user for the present session. One answer is sufficient for that session, and the permission ends with the session.
    - A session is one continuous use of one unlocked application by one person on one device. A sign-out, a lock, a restart or a change of the person ends it. The application sets the other ends, for example a time limit.
    - An application can offer a separate agreement for the later sessions of the same user on that device. It is off at the start, the application shows that it is on, and the user can end it. A change of its text also ends it. With this agreement, a server also processes a message or a fact only in a live session.
    - The permission to process is different from the permission to keep data on a server, and one does not give the other. To store, back up and erase the data is a part of the permission to keep it.
    - The user agrees one time for a chat before screened text goes to a cloud model.
    - Each other text of the user in a request to a remote model passes the same screen, for example a part of the history.
    - A model on the device can use such information.
5. **The data of a user stays with the user.** When the store is on the device, a server keeps no data of the loop of that user. Four exceptions apply, and the application declares each one:
    - the necessary data for the login and the payment;
    - the record of a server check, with only the facts that the check needs. A request for a server check also has only those facts;
    - an optional encrypted backup that the server cannot read;
    - for a usage limit, the number of the requests of the user and their cost, under a random label. The record has no content of a request and no identifier of a person. The server uses it only for the limit and erases it when the period ends.
6. **No data of a user in a log or in telemetry.** Telemetry has counts of what the application did. It does not identify a person.
7. **Each capture has a receipt, and each pass has a record.** One event is one pass. Each event that captures information about a user has a receipt, and that receipt is the record of its pass. One submission has one receipt, also when it gives several facts. An action that captures no such information needs no capture receipt. A replay of a pass checks the state and the ranked list. It calls no model, sends no notification again and does no external action again.
8. **The declaration is the contract.** The application gives one versioned declaration, and each value that tuning can change is in it. A check command validates each version. The loop runs only from an activated version of the declaration. A person accepts each part of a version before its activation. One exception applies. An application can declare a policy with fixed checks for the graph and the tables of the router, and that policy then accepts those parts. Nothing activates from telemetry alone.
9. **Vazhi decides the order.** Ottam changes no order of the ranked list. It keeps only the first steps of the list, to the list limit of the declaration. The limit is from 1 to 3 steps, and the default is 3. A function that selects a step can get this list. A function that writes a reply gets only the approved plan, with one step of the list maximum. A turn with no step gives the model no step. A later release can add promoted outcomes, with a limit of 5 steps maximum.
10. **An intent needs the user.** A model can propose an intent of a user. Only a confirmation of the user makes it a goal, and each new intent needs a new confirmation. Ottam gives a confirmed goal to vazhi as the focus of the user, and vazhi uses it in the order.
11. **The link is strict.** A component shows a fact only through a declared binding. Each edit of a value goes through the admission gate.
12. **The context of a model call is exact and short.** It is a pure function of the activated declaration, the named fields and their states, the list or the approved plan, the selected passages and the selected history. The declaration names each decision of the application that selects these inputs, and the record of the pass keeps those decisions. A function names what it needs.
13. **Closed results.** A missing value, an unknown ID or a field that is not declared gives a refusal with a reason code. Ottam never uses a default in place of a missing value.
14. **Direct dependencies only.** The core is a Go module. It uses the standard library and the cores of the projects in the table of the Purpose. To add a different dependency, first amend this principle.
15. **The spec comes first.** A change of behavior is a change of the specification and of the conformance vectors, before the code.

## Evidence

The specification has authority over the implementation. The conformance vectors have authority over the claims. An expected outcome comes from the specification or from a calculation by hand, never from an implementation run. Each refusal vector has a positive pair.

Each implementation of the core passes the same vectors. A replay of each pass of an example gives the result `equal`. After a withdrawal, a replay gives for each pass the result that the specification defines, and it never gives `equal` for a comparison that it did not do. Keep a failed case with its vector.

A test of a route to a provider shows only the behavior that the test can observe. It does not show what a provider keeps. Do not claim speed, model quality, privacy or business results without a test that shows them.

## Contributions

Do not add private application material, product names, customer data, credentials or generated binaries. Examples and test data are synthetic and neutral, for example a library desk or a toy shop. Review each example before its first commit. The license is Apache-2.0.

## Governance

<!-- governance:start v1 -->
This project follows the project standard in `docs/STANDARD.md`. That file is an exact copy from `mohanraj00/.github`. The standard owns the rules for builds, reviews, approvals and CI. A project exception to the standard is valid only when the standard records it.

The documents own these topics:

- `CONSTITUTION.md`: the purpose, the boundaries, the principles, the evidence rules, the contribution rules and the version log.
- `docs/STANDARD.md`: the builds, the reviews, the approvals and CI.
- `AGENTS.md`: the layout, the check command and the review guidelines.
- `CLAUDE.md` and `GEMINI.md`: imports only.

These rules apply to each change:

1. A harness does not review its own change. The Codex security review is the one exception, as the standard says.
2. The agents use the owner login. An agent never approves a PR and never merges a level 1 PR. An agent never adds the labels `accepted`, `security-reviewed`, `cross-reviewed` or `ready-for-review`.
3. The owner merges each level 1 PR.
4. Each tag, release, package publication, visibility change and outreach step needs a separate owner approval.
<!-- governance:end v1 -->

## Amendment

Change this constitution when the owner changes direction or evidence changes a decision. A change is a level 1 PR. Record the reason in the change, and add an entry to the version log.

Change the governance block only with a new version of the template in `mohanraj00/.github`.

## Version log

### Version 5, 2027-01-02

Principle 4 gets the rule for the permission of a session. Reason: the earlier text needs the permission of the user for a server of the operator, but it does not say how long that permission continues. A permission with no end can surprise a user in a later session, for example on a shared browser (#129).

### Version 4, 2026-12-29

The evidence rules define the replay after a withdrawal. Reason: a withdrawal erases the inputs of some passes, so a replay cannot compare these passes (#14).

### Version 3, 2026-12-15

Principle 9 gives a function that writes a reply only the approved plan, with one step of the list maximum. A turn with no step gives the model no step. Principle 12 adds the states of the fields, the approved plan and the decisions of the application that select the inputs of the context. The boundaries say that a model writes a response from the approved plan. Reason: in #47 a turn can have no step, and in #55 a reply function gets only the plan. The earlier texts gave the list to each model call (#58).

### Version 2, 2026-12-13

Principle 5 permits a fourth exception: a server can count the requests and the cost of each user for the current period, under a random label. Reason: an operator cannot apply a usage limit for each user without a count at the server. The owner permitted counts only (#43).

### Version 1, 2026-12-11

The first version of the constitution. Reason: the start of the project.
