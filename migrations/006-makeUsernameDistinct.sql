ALTER TABLE calorieTracking.users MODIFY COLUMN `username` varchar(200) UNIQUE;
UPDATE metadata SET value="6" WHERE `key`="migrations";
