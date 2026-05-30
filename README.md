# FlexiKanban Subsystem Andrew

This repository contains the parts of the FlexiKanban project that belong to Andrew Shashkov's subsystem scope.

## Structure

- `FlexiKanban-frontend` contains the public pages, board workspace UI, task cards, file widgets, task analysis and split-service integration on the client side.
- `FlexiKanbanBackend` contains the backend services in scope: `project-service-main`, `chat-service`, and related scripts.
- `FlexiKanbanSplitModel` contains the FastAPI split service, Kafka integration, ML worker, datasets, tests, and deployment configuration.

## Excluded Local Artifacts

The repository intentionally does not include local caches, virtual environments, secrets, logs, nested `.git` directories, or large trained model files.

For the split service, model artifacts from `FlexiKanbanSplitModel/models` should be restored separately when needed. Environment files should be created from the checked-in `.env.example` files.
