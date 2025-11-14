CREATE PROCEDURE distribute_tournament_prizes(IN t_id CHAR(36))
BEGIN
          DECLARE total_prize INTEGER;
          DECLARE first_prize INTEGER;
          DECLARE second_prize INTEGER;
          DECLARE third_prize INTEGER;

          SELECT prize INTO total_prize
          FROM tournament
          WHERE id = t_id;

          SET first_prize = ROUND(total_prize * 0.50);
          SET second_prize = ROUND(total_prize * 0.30);
          SET third_prize = ROUND(total_prize * 0.20);

          UPDATE player p
          JOIN (
              SELECT player_id,
                     RANK() OVER (ORDER BY bet DESC, joined_at ASC) AS player_rank
              FROM tournament_player
              WHERE tournament_id = t_id
          ) AS ranked_players ON p.id = ranked_players.player_id
          SET p.balance = CASE
              WHEN ranked_players.player_rank = 1 THEN p.balance + first_prize
              WHEN ranked_players.player_rank = 2 THEN p.balance + second_prize
              WHEN ranked_players.player_rank = 3 THEN p.balance + third_prize
              ELSE p.balance
          END
          WHERE ranked_players.player_rank <= 3;

          -- Update the place column in TournamentPlayer table
          UPDATE tournament_player tp
          JOIN (
              SELECT player_id, tournament_id,
                     RANK() OVER (ORDER BY bet DESC, joined_at ASC) AS player_rank
              FROM tournament_player
              WHERE tournament_id = t_id
          ) AS ranked_players
          	ON tp.player_id = ranked_players.player_id
          	AND tp.tournament_id = ranked_players.tournament_id
          SET tp.place = ranked_players.player_rank
          WHERE tp.tournament_id = t_id;
  END