-- Remove the ranks installed by migration 45 while leaving NPC skill IDs independent.
CREATE TEMP TABLE gx_retired_ep5_ranks (SkillID INTEGER, SkillLevel INTEGER, PRIMARY KEY(SkillID, SkillLevel));
WITH RECURSIVE ids(id) AS (SELECT 340 UNION ALL SELECT id+1 FROM ids WHERE id<366),
    ranks(rank) AS (VALUES (1), (2), (3))
INSERT INTO gx_retired_ep5_ranks
SELECT id, rank FROM ids CROSS JOIN ranks WHERE id<>357 AND (id<>358 OR rank=1);

DELETE FROM PS_GameData_CharQuickSlots AS q
WHERE q.Bag=100
AND EXISTS (SELECT 1 FROM PS_GameData_CharSkills s JOIN gx_retired_ep5_ranks r USING (SkillID, SkillLevel)
            WHERE s.CharID=q.CharID AND s.Number=q.Number)
AND NOT EXISTS (SELECT 1 FROM PS_GameData_CharSkills s
                WHERE s.CharID=q.CharID AND s.Number=q.Number AND s.Del=0
                AND (s.SkillID,s.SkillLevel) NOT IN (SELECT SkillID,SkillLevel FROM gx_retired_ep5_ranks));
DELETE FROM PS_GameData_CharSkills WHERE (SkillID,SkillLevel) IN (SELECT SkillID,SkillLevel FROM gx_retired_ep5_ranks);
DELETE FROM PS_GameData_CharApplySkills WHERE (SkillID,SkillLevel) IN (SELECT SkillID,SkillLevel FROM gx_retired_ep5_ranks);
DELETE FROM GX_ResetSkillCooldowns WHERE SkillID IN (SELECT SkillID FROM gx_retired_ep5_ranks);
DELETE FROM PS_GameDefs_Skills WHERE (SkillID,SkillLevel) IN (SELECT SkillID,SkillLevel FROM gx_retired_ep5_ranks);
DROP TABLE gx_retired_ep5_ranks;
