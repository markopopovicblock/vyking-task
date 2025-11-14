CREATE TABLE IF NOT EXISTS `tournament_player` (
       `id` BIGINT NOT NULL AUTO_INCREMENT,
       `tournament_id` BIGINT NOT NULL,
       `player_id` BIGINT NOT NULL,
       `place` INT DEFAULT NULL,
       `bet` BIGINT NOT NULL,
       `joined_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
       `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
       `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
       PRIMARY KEY (`id`),
    CONSTRAINT `fk_tournament_player_tournament`
    FOREIGN KEY (`tournament_id`) REFERENCES `tournament` (`id`)
    ON UPDATE CASCADE
    ON DELETE CASCADE,
    CONSTRAINT `fk_tournament_player_player`
    FOREIGN KEY (`player_id`) REFERENCES `player` (`id`)
    ON UPDATE CASCADE
    ON DELETE CASCADE
);