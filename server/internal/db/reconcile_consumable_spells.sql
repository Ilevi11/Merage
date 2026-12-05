-- Item.SData stores one byte of Range. Recover only documented item aliases.
UPDATE PS_GameDefs_Items SET Range=Range+256
WHERE (ItemID, Range) IN (VALUES
    (44089,12),(44090,13),(44091,14),(44099,20),(44100,20),(44101,20),
    (44102,21),(44103,21),(44104,21),(44105,22),(44106,22),(44107,22),
    (44108,23),(44109,23),(44110,23),(44152,12),(44153,14),(44154,13),
    (44213,17),(44214,17),(44217,18),(44218,18),(44219,19),(44220,19),
    (44221,18),(44222,19),(44223,14),(44224,13),(44225,12),(100092,1),
    (100093,1),(100094,1),(100095,0),(100096,0),(100097,0),(100098,2),
    (100099,2),(100100,2),(100101,3),(100102,3),(100103,3),(100104,4),
    (100105,4),(100106,4),(100114,6),(100118,7),(100119,7),(100120,7),
    (100121,8),(100122,8),(100123,8),(100124,9),(100125,9),(100126,9),
    (100134,15),(100135,16),(100145,24),(100146,24),(100147,24),(100148,25),
    (100149,25),(100150,25),(100151,26),(100152,26),(100153,26),(100154,27),
    (100155,27),(100156,27),(100157,28),(100158,28),(100159,28),(100160,29),
    (100161,29),(100162,29),(100200,18),(100201,19),(100255,71))
  AND ItemID=Type*1000+TypeID AND AttackTime BETWEEN 1 AND 3 AND Special IN (0,50);

-- Restore the GM EXP Stone and its previously installed skill from the exact legacy placeholders.
UPDATE PS_GameDefs_Items SET ItemName='GM EXP Stone', Range=250, AttackTime=2
WHERE ItemID=44242 AND Type=44 AND TypeID=242 AND Special=0
  AND ((ItemName='???177' AND Range=0 AND AttackTime=0)
    OR (ItemName='GM???? ??' AND Range=250 AND AttackTime=2));
UPDATE PS_GameDefs_Skills
SET SkillName='GM EXP Stone', TypeEffect=4, TypeDetail=82, KeepTime=24, FixRange=1,
    AbilityType1=35, AbilityValue1=50
WHERE SkillID=250 AND SkillLevel=2 AND SkillName='Mini Sun EXP StoneED'
  AND TypeEffect=0 AND TypeDetail=0 AND KeepTime=0 AND FixRange=0
  AND AbilityType1=0 AND AbilityValue1=0 AND AbilityType2=0 AND AbilityType3=0
  AND EXISTS (SELECT 1 FROM PS_GameDefs_Items
              WHERE ItemID=44242 AND Range=250 AND AttackTime=2 AND Special=0);

-- Rank three of these remedies advertises +80 for one hour until death.
UPDATE PS_GameDefs_Skills SET AbilityValue1=80
WHERE (SkillID, AbilityType1) IN (VALUES (280,4),(281,5),(282,8),(283,9),(284,6),(285,7))
  AND SkillLevel=3 AND TypeEffect=4 AND TypeDetail=82 AND KeepTime=3600 AND FixRange=0
  AND AbilityValue1=0 AND AbilityType2=0 AND AbilityType3=0;

-- Reapply the GX values if a full client skill import restored the native aliases.
UPDATE PS_GameDefs_Skills SET AbilityValue1=50
WHERE SkillID IN (222,223,250,251,272) AND SkillLevel=1 AND TypeEffect=4
  AND TypeDetail=82 AND AbilityType1=35 AND AbilityValue1=1;
UPDATE PS_GameDefs_Skills SET AbilityType1=35, AbilityValue1=20
WHERE SkillID IN (231,232,233) AND SkillLevel=1 AND TypeEffect=4
  AND TypeDetail=82 AND AbilityType1=SkillID-191 AND AbilityValue1=1;
UPDATE PS_GameDefs_Skills SET AbilityValue1=100
WHERE SkillID IN (212,213,214) AND SkillLevel=1 AND TypeEffect=4
  AND TypeDetail=82 AND AbilityType1=SkillID-192 AND AbilityValue1=300;
