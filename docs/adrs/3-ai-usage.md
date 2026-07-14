
# Title: AI Usage and Scope

## Status:
Approved

## Context
AI has become a non-negotiable tool in software development. AI is used in different ways, as a peer programmer or code generation tool. This ADR outlines how AI will be used in this project.

## Decision
One of the goals for starting this project was to understand the intricacies of Go and how it works. With that in mind, AI will not be used for `code generation` as this defeats that goal.

If AI is going to be used, it will be limited to 2 things, namely

- **Code Review:** Tools like `CodeRabbit`, `Gemini Code Assist` will be used to review code whenever a new PR is opened or a commit is sent to an existing PR.

- **Grammar Check:** This project is heavily dependent on documentation. Occasionally, I may use AI to refine the document I have written. The flow includes: - Make a draft of the document, then prompt `Gemini` to review and optimise the document. Grammarly is also a good tool that can be use in place of AI.

See [here for an example](https://share.gemini.google/4o3YNvblWnok)

>> [!IMPORTANT]
>> Our style of writting must not be lost. We must still sound like us(humans) and not mechnical.


## Consequence  

### Positive

* **Second Eye:** AI will act as a second eye that catches potential bugs or non-idiomatic approaches before it makes it to the main branch or production.

* **Concise Documentation:** The documentation will be concise and focus on the issue it addresses. Fewer grammatical errors.

### Negative
* **Normal Human speed:** Since AI is not used for code generation, features and tasks will be completed at the regular human speed.

