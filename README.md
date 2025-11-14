# How to run this project

> You will need Docker and Docker Compose

### 1. Note about Environment Variables

For simplicity of starting the project i've left .env file with all of the variables on github, but in production environment that should not be the case

### 2. Command

Go to the root of the project and just run

``docker compose up --build``

# Description
There are multiple migration sql scripts that will run on project start, as well as seeders that will populate the database automatically so the logic can be tested.

### Database Structure
 
    Tables:
    - player
    - tournament
    - tournament_player

    Procedures:
    - distribute_tournament_prizes

    player represents a user who has an account, joins tournaments, and places bets.
    tournament represents a tournament with a defined structure and prize pool.
    tournament_player represents a player’s participation in a specific tournament, including their bet, join time, and final position.

    Stored procedure acts like a function that is executed when a tournament ends.

By adding the joinedAt column, we resolved an edge case where two players could have identical bets. In such a situation, we can determine the winner by who joined first (in reality, there might instead be prize sharing or another factor besides joined_at)


#### Optimization:
All filtering, checks, and calculations should be performed directly in the database query whenever possible. This reduces unnecessary code execution in the application and avoids multiple round-trips to the database, improving overall performance. Pagination has also been implemented to efficiently handle large datasets.
#### Handling Edge Cases:
While edge cases can be managed at the database level, it's crucial to prevent invalid or inconsistent data from entering queries in the first place. Ensuring proper validation and constraints helps maintain data integrity and prevents unexpected behavior in the database.

### How could CTEs and Functions be used in more complex situations

Pre-filter or transform data before the main query, allowing multiple operations in one call.

Centralize shared logic so different parts of the app can reuse it easily.
