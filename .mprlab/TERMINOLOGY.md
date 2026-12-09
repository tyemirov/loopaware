# Repository Terminology

This file contains the approved technical nouns and technical verbs for repository documentation.

Use this file with `.mprlab/AGENTS.DOCS.md`. Apply the ASD-STE100 dictionary only within explicitly selected formal STE scope.

Keep this glossary focused on technical terms. For formal STE scope, use the ASD-STE100 dictionary for general words.

Give each term one meaning. Use the same term for the same concept in all documents.

## MPR Lab Technical Nouns

- `emulator`: Software that reproduces a device runtime for application tests.
- `physical device`: Hardware used to run an application or do a device test.
- `simulator`: Software that models a device environment for application tests.

- `acceptance criteria`: Conditions that show that a change has the necessary behavior.
- `active issue tracker`: The canonical file that contains current work.
- `ADR`: An architecture decision record.
- `adapter`: A code unit that connects a core module to an external system.
- `agent guide`: A file that gives binding instructions to an agent.
- `API`: A repository-owned application programming interface.
- `API contract`: The canonical schema and behavior of an API.
- `ASD-STE100`: The Simplified Technical English standard for technical documentation.
- `architecture`: The structure, boundaries, and ownership of a software system.
- `App Store Connect`: The Apple service that receives and manages iOS store artifacts.
- `artifact`: A file or image that a build, release, or generator creates.
- `backlog`: The set of unresolved issues in the active issue tracker.
- `backend client`: A code unit that sends requests to a backend.
- `browser frontend`: A user interface that operates in a web browser.
- `build`: A process or output that converts source code into an artifact.
- `changelog`: A file that records completed changes for releases.
- `CI`: The repository continuous-integration system.
- `CLI`: A command-line interface.
- `code path`: A sequence of operations in source code.
- `config`: Source-controlled configuration data.
- `container`: An isolated runtime package with an application and its dependencies.
- `contract`: A binding definition of behavior, data, or ownership.
- `documentation`: Technical information in repository documents.
- `coverage`: Evidence that tests exercise specified behavior.
- `dependency`: An external or internal component that a system requires.
- `deployment`: An operation that changes a runtime environment.
- `domain type`: A type that represents validated domain data.
- `EAS`: Expo Application Services for hosted build, submission, and update operations.
- `endpoint`: One HTTP API address and its operation.
- `end user`: The person who requests or receives the agent work.
- `Expo`: A framework and source config system for React Native mobile clients.
- `Expo CLI`: The Expo command-line tool for local development and native project generation.
- `Google Play`: The Google service that receives and manages Android store artifacts.
- `issue`: One tracked unit of work.
- `issue tracker`: A file or system that contains issues.
- `language checker`: A tool that finds specified language errors.
- `language review`: An agent-owned examination of text against language rules and terminology.
- `manifest`: A source-controlled file that declares resources or configuration.
- `mobile client`: An application for a mobile platform.
- `mobile store artifact`: A signed `.ipa` or `.aab` file for store publication.
- `native toolchain`: The platform tools that build and sign a mobile store artifact.
- `payload`: Structured data that crosses a system boundary.
- `PDF`: A file that uses the Portable Document Format.
- `PRD`: A product requirement document.
- `producing agent`: The agent that creates or changes technical prose.
- `pull request`: A proposed Git change for review and merge.
- `repository`: A source-controlled project and its files.
- `reference cache`: A private local directory that stores a verified official reference.
- `route`: An API or user-interface address and its handler.
- `runbook`: A technical procedure for an operator or agent.
- `runtime`: An operating instance of a service or application.
- `schema`: A machine-readable definition of structured data.
- `SHA-256`: A cryptographic digest that identifies the verified official reference.
- `source code`: Human-readable instructions that define software behavior.
- `source blocker`: A failure that prevents access to a necessary official source.
- `stack guide`: An agent guide for one language, framework, or runtime.
- `STE reference`: The verified official ASD-STE100 PDF that controls a language review.
- `store publisher`: A repository-owned tool that submits a mobile store artifact directly to its store.
- `technical document`: A repository document that contains technical information or instructions.
- `technical noun`: A subject-field noun that the repository approves.
- `technical prose`: English technical text outside code and source-controlled literals.
- `technical verb`: A subject-field verb that the repository approves.
- `validation`: Evidence that a change obeys its current contract.
- `worktree`: A Git checkout that has its own working directory.

- `characterization test`: An integration test that records current public behavior before a refactor.
- `file permission mode`: A number or symbol that gives filesystem access bits.
- `GitHub Pages`: The GitHub service that hosts a static website from a repository branch.
- `integration test`: A test of real product logic and component interactions through a public entry point, with controlled dependencies when necessary.
- `inverted test pyramid`: The MPR Lab test strategy with integration tests as the primary layer and focused unit tests where useful.
- `production code`: Source code that implements repository behavior outside the test suite.
- `public entry point`: An interface through which a user or caller uses repository behavior.
- `static website`: A browser frontend that uses generated files without a website server runtime.
- `test-driven development`: A coding sequence that uses a failing integration test before a production code change.
- `unit test`: A test that isolates one code unit from its collaborators.
- `website hostname`: The hostname that identifies a public static website.

- `dependency injection`: A design that supplies a component's dependencies from outside that component.
- `modal editor`: A modal that creates or changes application data.
- `interface style`: The visual and navigation approach of an application or screen: `native` or `artistic`.
- `navigation chrome`: The bars, toolbars, and controls that surround screen content and let the user move between screens.
- `MPR Lab governance block`: The root `AGENTS.md` text between the `<!-- BEGIN MPRLAB-GOVERNANCE -->` and `<!-- END MPRLAB-GOVERNANCE -->` markers. The normalizer replaces this text.

## Repository Technical Nouns

- `statistics icon`: The mobile header control that opens reports for all sites that the account can view.
- `Statistics screen`: The mobile screen that shows traffic for all sites that the account can view.
- `portfolio report`: A traffic report that combines counts for a selected set of sites.

- `export compliance`: The App Store Connect record of an application's encryption use for build distribution.
- `encryption declaration`: A build setting or store value that identifies whether an application uses non-exempt encryption.

- `favicon`: A small site image collected from the website and stored by the API.
- `site card`: A mobile control that selects one authorized site's dashboard.
- `site filter`: A control that limits the displayed site cards by name or configured origin.
- `search icon`: A magnifying-glass symbol that opens the site filter.

- `avatar`: An account image or symbol that identifies the signed-in operator in the mobile header.
- `avatar menu`: The account menu that opens from the avatar control.
- `settings screen`: The mobile screen that contains account details, roles, theme selection, and sign-out.
- `theme`: The selected light, dark, or system appearance of the mobile interface.
- `role`: An account or site access classification supplied by the authenticated API.
- `traffic interval`: The time window selected for traffic metrics and lists.
- `visit count`: The number of page views displayed for a traffic row.
- `unique visitor count`: The number of distinct nonempty visitor identifiers in one site, time window, and result bucket.
- `page view`: One non-bot traffic record, including repeat views from the same visitor.
- `returning visitor`: A visitor with more than one page view in the selected time window.

- `scene lifecycle`: The UIKit contract that connects application windows to scenes.

- `network prefix`: The first three decimal octets of the private IPv4 network for integration tests.
- `subnet`: The isolated IPv4 network that contains the integration services.
- `trusted proxy`: A proxy address whose forwarding metadata the server accepts.

- `MCP`: Model Context Protocol, which connects clients to application tools and data.
- `MCP tool`: A named application operation available through MCP.
- `Streamable HTTP`: The MCP transport that sends protocol requests through HTTP.
- `JSON-RPC`: The request and response format that the MCP SDK processes.
- `OAuth`: The authorization protocol that supplies access tokens for protected resources.
- `access token`: An OAuth credential that permits access to a protected resource.
- `authorization grant`: The approved relation between an account, client, resource, and scopes.
- `scope`: A named permission in an authorization grant.
- `PKCE`: Proof Key for Code Exchange, which binds an authorization code to its requesting client.
- `JWKS`: A JSON Web Key Set that supplies public token verification keys.
- `principal`: The verified identity and application role used for resource authorization.
- `identity link`: A stored association between a verified TAuth subject and a LoopAware account.
- `subject`: The tenant-specific TAuth account identifier in a verified token.
- `session binding`: An identifier for one authorized account, client, and grant relation.
- `cursor`: A bounded pagination value that identifies the next query position.
- `keyset pagination`: A query method that selects records after a specified ordered position.
- `query service`: Application code that authorizes and reads data independently of its transport.
- `read-only tool`: An MCP operation that reads application data without a domain mutation or external operation.

- `signing identity`: A certificate and its corresponding private key for code signing.
- `PKCS#12 file`: A file that contains a certificate and its private key.
- `provisioning profile`: An Apple record that connects an application identifier to a certificate and distribution method.
- `keychain`: The operating-system store that supplies a private signing identity to native tools.
- `build intent`: A record that binds a native build to its source, request, and allocated build number.

- `aggregate analytics`: Analytics that retain combined counts without individual visit records.
- `traffic profile`: A site setting that selects the permitted analytics collection behavior.
- `visitor identifier`: A value that associates requests with one visitor or device.
- `request log`: A persistent record of an HTTP request and its result.
- `retention period`: The maximum time that a specified data class remains in storage.
- `parental gate`: An application control that restricts access to a parent area.
- `data declaration`: A store statement about the application's actual data collection and use.
- `raw analytics record`: A stored record that describes one individual analytics request.
- `metric`: A measured quantity with one specified meaning.
- `reverse proxy`: A service that receives network requests and forwards them to an application.
- `atomic increment`: A database operation that adds to a counter without a lost concurrent update.
- `backup restore`: An operation that returns stored backup data to an active data store.

## MPR Lab Technical Verbs

- `archive`: Move completed history from the active issue tracker to durable storage.
- `authenticate`: Confirm the identity of a client or user.
- `authorize`: Confirm that an identity can do an operation on a resource.
- `build`: Convert source code into an executable or generated artifact.
- `cache`: Store a verified reference outside a target repository for repeated use.
- `commit`: Record a Git change in repository history.
- `configure`: Set source-controlled values that control system behavior.
- `deploy`: Change a runtime environment to use a specified artifact and configuration.
- `file`: Add an issue to the active issue tracker.
- `generate`: Create an artifact from its canonical source.
- `lint`: Use static rules to find source or document errors.
- `merge`: Add the changes from a pull request to its target branch.
- `normalize`: Change a file to obey one canonical format or contract.
- `parse`: Convert input data into a typed internal value.
- `publish`: Make an artifact available outside the source repository.
- `refactor`: Change code structure without a change to public behavior.
- `regenerate`: Create a generated artifact again from its canonical source.
- `redistribute`: Provide a third-party reference outside its approved distribution method.
- `render`: Convert source data into a visible or machine-readable output.
- `retrieve`: Get an official reference from its approved source.
- `review`: Examine an artifact against its requirements and record the result.
- `scan`: Use an automated process to find specified source patterns.
- `serialize`: Convert a typed value into a transport or storage representation.
- `validate`: Confirm that an input or artifact obeys its contract.
- `verify`: Confirm a result at its public or runtime boundary.

Use the simple present, simple past, simple future, imperative, or infinitive form of these verbs.

## Repository Technical Verbs

Add repository-specific technical verbs below this line.

```text
- `term`: Definition with one meaning and the approved verb forms.
```
