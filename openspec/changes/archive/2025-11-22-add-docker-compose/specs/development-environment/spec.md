## ADDED Requirements
### Requirement: Docker Compose PostgreSQL Configuration
The project SHALL provide a docker-compose.yml file that runs PostgreSQL 18 in a container with the name prefix "trezo-funk-".

#### Scenario: Start PostgreSQL container
- **WHEN** developer runs `docker-compose up`
- **THEN** PostgreSQL 18 container starts with name prefix "trezo-funk-"
- **AND** container is accessible on localhost port 5432

#### Scenario: Persistent data storage
- **WHEN** PostgreSQL container is restarted
- **THEN** database data persists across restarts
- **AND** no data loss occurs

#### Scenario: Environment configuration
- **WHEN** container starts
- **THEN** appropriate PostgreSQL environment variables are set
- **AND** database is ready for connections within reasonable time

#### Scenario: Container naming convention
- **WHEN** container is running
- **THEN** container name follows "trezo-funk-" prefix pattern
- **AND** name is easily identifiable in Docker listings