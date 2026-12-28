// PBH Ref: include/constants/items.h
package constants

// Item identifica cada objeto del juego (incluye alias históricos y alias de MT/MO desde tms_hms.h).
type Item uint16

const (
	ItemNone Item = 0

	// Poké Balls
	ItemPokeBall Item = 1
	ItemGreatBall Item = 2
	ItemUltraBall Item = 3
	ItemMasterBall Item = 4
	ItemPremierBall Item = 5
	ItemHealBall Item = 6
	ItemNetBall Item = 7
	ItemNestBall Item = 8
	ItemDiveBall Item = 9
	ItemDuskBall Item = 10
	ItemTimerBall Item = 11
	ItemQuickBall Item = 12
	ItemRepeatBall Item = 13
	ItemLuxuryBall Item = 14
	ItemLevelBall Item = 15
	ItemLureBall Item = 16
	ItemMoonBall Item = 17
	ItemFriendBall Item = 18
	ItemLoveBall Item = 19
	ItemFastBall Item = 20
	ItemHeavyBall Item = 21
	ItemDreamBall Item = 22
	ItemSafariBall Item = 23
	ItemSportBall Item = 24
	ItemParkBall Item = 25
	ItemBeastBall Item = 26
	ItemCherishBall Item = 27

	// Medicine
	ItemPotion Item = 28
	ItemSuperPotion Item = 29
	ItemHyperPotion Item = 30
	ItemMaxPotion Item = 31
	ItemFullRestore Item = 32
	ItemRevive Item = 33
	ItemMaxRevive Item = 34
	ItemFreshWater Item = 35
	ItemSodaPop Item = 36
	ItemLemonade Item = 37
	ItemMoomooMilk Item = 38
	ItemEnergyPowder Item = 39
	ItemEnergypowder Item = ItemEnergyPowder // Pre-Gen VI name
	ItemEnergyRoot Item = 40
	ItemHealPowder Item = 41
	ItemRevivalHerb Item = 42
	ItemAntidote Item = 43
	ItemParalyzeHeal Item = 44
	ItemParlyzHeal Item = ItemParalyzeHeal // Pre-Gen VI name
	ItemBurnHeal Item = 45
	ItemIceHeal Item = 46
	ItemAwakening Item = 47
	ItemFullHeal Item = 48
	ItemEther Item = 49
	ItemMaxEther Item = 50
	ItemElixir Item = 51
	ItemElixer Item = ItemElixir // Pre-Gen III name
	ItemMaxElixir Item = 52
	ItemMaxElixer Item = ItemMaxElixir // Pre-Gen III name
	ItemBerryJuice Item = 53
	ItemSacredAsh Item = 54
	ItemSweetHeart Item = 55
	ItemMaxHoney Item = 56

	// Regional Specialties
	ItemPewterCrunchies Item = 57
	ItemRageCandyBar Item = 58
	ItemRagecandybar Item = ItemRageCandyBar // Pre-Gen VI name
	ItemLavaCookie Item = 59
	ItemOldGateau Item = 60
	ItemCasteliacone Item = 61
	ItemLumioseGalette Item = 62
	ItemShalourSable Item = 63
	ItemBigMalasada Item = 64

	// Vitamins
	ItemHPUp Item = 65
	ItemProtein Item = 66
	ItemIron Item = 67
	ItemCalcium Item = 68
	ItemZinc Item = 69
	ItemCarbos Item = 70
	ItemPPUp Item = 71
	ItemPPMax Item = 72

	// EV Feathers
	ItemHealthFeather Item = 73
	ItemHealthWing Item = ItemHealthFeather // Pre-Gen VIII name
	ItemMuscleFeather Item = 74
	ItemMuscleWing Item = ItemMuscleFeather // Pre-Gen VIII name
	ItemResistFeather Item = 75
	ItemResistWing Item = ItemResistFeather // Pre-Gen VIII name
	ItemGeniusFeather Item = 76
	ItemGeniusWing Item = ItemGeniusFeather // Pre-Gen VIII name
	ItemCleverFeather Item = 77
	ItemCleverWing Item = ItemCleverFeather // Pre-Gen VIII name
	ItemSwiftFeather Item = 78
	ItemSwiftWing Item = ItemSwiftFeather // Pre-Gen VIII name

	// Ability Modifiers
	ItemAbilityCapsule Item = 79
	ItemAbilityPatch Item = 80

	// Mints
	ItemLonelyMint Item = 81
	ItemAdamantMint Item = 82
	ItemNaughtyMint Item = 83
	ItemBraveMint Item = 84
	ItemBoldMint Item = 85
	ItemImpishMint Item = 86
	ItemLaxMint Item = 87
	ItemRelaxedMint Item = 88
	ItemModestMint Item = 89
	ItemMildMint Item = 90
	ItemRashMint Item = 91
	ItemQuietMint Item = 92
	ItemCalmMint Item = 93
	ItemGentleMint Item = 94
	ItemCarefulMint Item = 95
	ItemSassyMint Item = 96
	ItemTimidMint Item = 97
	ItemHastyMint Item = 98
	ItemJollyMint Item = 99
	ItemNaiveMint Item = 100
	ItemSeriousMint Item = 101

	// Candy
	ItemRareCandy Item = 102
	ItemExpCandyXS Item = 103
	ItemExpCandyS Item = 104
	ItemExpCandyM Item = 105
	ItemExpCandyL Item = 106
	ItemExpCandyXL Item = 107
	ItemDynamaxCandy Item = 108

	// Medicinal Flutes
	ItemBlueFlute Item = 109
	ItemYellowFlute Item = 110
	ItemRedFlute Item = 111

	// Encounter-modifying Flutes
	ItemBlackFlute Item = 112
	ItemWhiteFlute Item = 113

	// Encounter Modifiers
	ItemRepel Item = 114
	ItemSuperRepel Item = 115
	ItemMaxRepel Item = 116
	ItemLure Item = 117
	ItemSuperLure Item = 118
	ItemMaxLure Item = 119

	ItemEscapeRope Item = 120

	// X Items
	ItemXAttack Item = 121
	ItemXDefense Item = 122
	ItemXDefend Item = ItemXDefense // Pre-Gen VI name
	ItemXSpAtk Item = 123
	ItemXSpecial Item = ItemXSpAtk // Pre-Gen VI name
	ItemXSpDef Item = 124
	ItemXSpeed Item = 125
	ItemXAccuracy Item = 126

	ItemDireHit Item = 127
	ItemGuardSpec Item = 128

	// Escape Items
	ItemPokeDoll Item = 129
	ItemFluffyTail Item = 130
	ItemPokeToy Item = 131

	ItemMaxMushrooms Item = 132

	// Treasures
	ItemBottleCap Item = 133
	ItemGoldBottleCap Item = 134
	ItemNugget Item = 135
	ItemBigNugget Item = 136
	ItemTinyMushroom Item = 137
	ItemTinymushroom Item = ItemTinyMushroom // Pre-Gen VI name
	ItemBigMushroom Item = 138
	ItemBalmMushroom Item = 139
	ItemBalmmushroom Item = ItemBalmMushroom // Pre-Gen VI name
	ItemPearl Item = 140
	ItemBigPearl Item = 141
	ItemPearlString Item = 142
	ItemStardust Item = 143
	ItemStarPiece Item = 144
	ItemCometShard Item = 145
	ItemShoalSalt Item = 146
	ItemShoalShell Item = 147
	ItemRedShard Item = 148
	ItemBlueShard Item = 149
	ItemYellowShard Item = 150
	ItemGreenShard Item = 151
	ItemHeartScale Item = 152
	ItemHoney Item = 153
	ItemRareBone Item = 154
	ItemOddKeystone Item = 155
	ItemPrettyFeather Item = 156
	ItemPrettyWing Item = ItemPrettyFeather // Pre-Gen VIII name
	ItemRelicCopper Item = 157
	ItemRelicSilver Item = 158
	ItemRelicGold Item = 159
	ItemRelicVase Item = 160
	ItemRelicBand Item = 161
	ItemRelicStatue Item = 162
	ItemRelicCrown Item = 163
	ItemStrangeSouvenir Item = 164

	// Fossils
	ItemHelixFossil Item = 165
	ItemDomeFossil Item = 166
	ItemOldAmber Item = 167
	ItemRootFossil Item = 168
	ItemClawFossil Item = 169
	ItemArmorFossil Item = 170
	ItemSkullFossil Item = 171
	ItemCoverFossil Item = 172
	ItemPlumeFossil Item = 173
	ItemJawFossil Item = 174
	ItemSailFossil Item = 175
	ItemFossilizedBird Item = 176
	ItemFossilizedFish Item = 177
	ItemFossilizedDrake Item = 178
	ItemFossilizedDino Item = 179

	// Mulch
	ItemGrowthMulch Item = 180
	ItemDampMulch Item = 181
	ItemStableMulch Item = 182
	ItemGooeyMulch Item = 183
	ItemRichMulch Item = 184
	ItemSurpriseMulch Item = 185
	ItemBoostMulch Item = 186
	ItemAmazeMulch Item = 187

	// Apricorns
	ItemRedApricorn Item = 188
	ItemBlueApricorn Item = 189
	ItemBluApricorn Item = ItemBlueApricorn // Pre-Gen VI name
	ItemYellowApricorn Item = 190
	ItemYlwApricorn Item = ItemYellowApricorn // Pre-Gen VI name
	ItemGreenApricorn Item = 191
	ItemGrnApricorn Item = ItemGreenApricorn // Pre-Gen VI name
	ItemPinkApricorn Item = 192
	ItemPnkApricorn Item = ItemPinkApricorn // Pre-Gen VI name
	ItemWhiteApricorn Item = 193
	ItemWhtApricorn Item = ItemWhiteApricorn // Pre-Gen VI name
	ItemBlackApricorn Item = 194
	ItemBlkApricorn Item = ItemBlackApricorn // Pre-Gen VI name

	ItemWishingPiece Item = 195
	ItemGalaricaTwig Item = 196
	ItemArmoriteOre Item = 197
	ItemDyniteOre Item = 198

	// Mail
	FirstMailIndex Item = 199
	ItemOrangeMail Item = FirstMailIndex
	ItemHarborMail Item = 200
	ItemGlitterMail Item = 201
	ItemMechMail Item = 202
	ItemWoodMail Item = 203
	ItemWaveMail Item = 204
	ItemBeadMail Item = 205
	ItemShadowMail Item = 206
	ItemTropicMail Item = 207
	ItemDreamMail Item = 208
	ItemFabMail Item = 209
	ItemRetroMail Item = 210

	// Evolution Items
	ItemFireStone Item = 211
	ItemWaterStone Item = 212
	ItemThunderStone Item = 213
	ItemThunderstone Item = ItemThunderStone // Pre-Gen VI name
	ItemLeafStone Item = 214
	ItemIceStone Item = 215
	ItemSunStone Item = 216
	ItemMoonStone Item = 217
	ItemShinyStone Item = 218
	ItemDuskStone Item = 219
	ItemDawnStone Item = 220
	ItemSweetApple Item = 221
	ItemTartApple Item = 222
	ItemCrackedPot Item = 223
	ItemChippedPot Item = 224
	ItemGalaricaCuff Item = 225
	ItemGalaricaWreath Item = 226
	ItemDragonScale Item = 227
	ItemUpgrade Item = 228
	ItemUpGrade Item = ItemUpgrade // Pre-Gen VIII name
	ItemProtector Item = 229
	ItemElectirizer Item = 230
	ItemMagmarizer Item = 231
	ItemDubiousDisc Item = 232
	ItemReaperCloth Item = 233
	ItemPrismScale Item = 234
	ItemWhippedDream Item = 235
	ItemSachet Item = 236
	ItemOvalStone Item = 237
	ItemStrawberrySweet Item = 238
	ItemLoveSweet Item = 239
	ItemBerrySweet Item = 240
	ItemCloverSweet Item = 241
	ItemFlowerSweet Item = 242
	ItemStarSweet Item = 243
	ItemRibbonSweet Item = 244

	ItemEverstone Item = 245

	// Nectars
	ItemRedNectar Item = 246
	ItemYellowNectar Item = 247
	ItemPinkNectar Item = 248
	ItemPurpleNectar Item = 249

	// Plates
	ItemFlamePlate Item = 250
	ItemSplashPlate Item = 251
	ItemZapPlate Item = 252
	ItemMeadowPlate Item = 253
	ItemIciclePlate Item = 254
	ItemFistPlate Item = 255
	ItemToxicPlate Item = 256
	ItemEarthPlate Item = 257
	ItemSkyPlate Item = 258
	ItemMindPlate Item = 259
	ItemInsectPlate Item = 260
	ItemStonePlate Item = 261
	ItemSpookyPlate Item = 262
	ItemDracoPlate Item = 263
	ItemDreadPlate Item = 264
	ItemIronPlate Item = 265
	ItemPixiePlate Item = 266

	// Drives
	ItemDouseDrive Item = 267
	ItemShockDrive Item = 268
	ItemBurnDrive Item = 269
	ItemChillDrive Item = 270

	// Memories
	ItemFireMemory Item = 271
	ItemWaterMemory Item = 272
	ItemElectricMemory Item = 273
	ItemGrassMemory Item = 274
	ItemIceMemory Item = 275
	ItemFightingMemory Item = 276
	ItemPoisonMemory Item = 277
	ItemGroundMemory Item = 278
	ItemFlyingMemory Item = 279
	ItemPsychicMemory Item = 280
	ItemBugMemory Item = 281
	ItemRockMemory Item = 282
	ItemGhostMemory Item = 283
	ItemDragonMemory Item = 284
	ItemDarkMemory Item = 285
	ItemSteelMemory Item = 286
	ItemFairyMemory Item = 287

	ItemRustedSword Item = 288
	ItemRustedShield Item = 289

	// Colored Orbs
	ItemRedOrb Item = 290
	ItemBlueOrb Item = 291

	// Mega Stones
	ItemVenusaurite Item = 292
	ItemCharizarditeX Item = 293
	ItemCharizarditeY Item = 294
	ItemBlastoisinite Item = 295
	ItemBeedrillite Item = 296
	ItemPidgeotite Item = 297
	ItemAlakazite Item = 298
	ItemSlowbronite Item = 299
	ItemGengarite Item = 300
	ItemKangaskhanite Item = 301
	ItemPinsirite Item = 302
	ItemGyaradosite Item = 303
	ItemAerodactylite Item = 304
	ItemMewtwoniteX Item = 305
	ItemMewtwoniteY Item = 306
	ItemAmpharosite Item = 307
	ItemSteelixite Item = 308
	ItemScizorite Item = 309
	ItemHeracronite Item = 310
	ItemHoundoominite Item = 311
	ItemTyranitarite Item = 312
	ItemSceptilite Item = 313
	ItemBlazikenite Item = 314
	ItemSwampertite Item = 315
	ItemGardevoirite Item = 316
	ItemSablenite Item = 317
	ItemMawilite Item = 318
	ItemAggronite Item = 319
	ItemMedichamite Item = 320
	ItemManectite Item = 321
	ItemSharpedonite Item = 322
	ItemCameruptite Item = 323
	ItemAltarianite Item = 324
	ItemBanettite Item = 325
	ItemAbsolite Item = 326
	ItemGlalitite Item = 327
	ItemSalamencite Item = 328
	ItemMetagrossite Item = 329
	ItemLatiasite Item = 330
	ItemLatiosite Item = 331
	ItemLopunnite Item = 332
	ItemGarchompite Item = 333
	ItemLucarionite Item = 334
	ItemAbomasite Item = 335
	ItemGalladite Item = 336
	ItemAudinite Item = 337
	ItemDiancite Item = 338

	// Gems
	ItemNormalGem Item = 339
	ItemFireGem Item = 340
	ItemWaterGem Item = 341
	ItemElectricGem Item = 342
	ItemGrassGem Item = 343
	ItemIceGem Item = 344
	ItemFightingGem Item = 345
	ItemPoisonGem Item = 346
	ItemGroundGem Item = 347
	ItemFlyingGem Item = 348
	ItemPsychicGem Item = 349
	ItemBugGem Item = 350
	ItemRockGem Item = 351
	ItemGhostGem Item = 352
	ItemDragonGem Item = 353
	ItemDarkGem Item = 354
	ItemSteelGem Item = 355
	ItemFairyGem Item = 356

	// Z-Crystals
	ItemNormaliumZ Item = 357
	ItemFiriumZ Item = 358
	ItemWateriumZ Item = 359
	ItemElectriumZ Item = 360
	ItemGrassiumZ Item = 361
	ItemIciumZ Item = 362
	ItemFightiniumZ Item = 363
	ItemPoisoniumZ Item = 364
	ItemGroundiumZ Item = 365
	ItemFlyiniumZ Item = 366
	ItemPsychiumZ Item = 367
	ItemBuginiumZ Item = 368
	ItemRockiumZ Item = 369
	ItemGhostiumZ Item = 370
	ItemDragoniumZ Item = 371
	ItemDarkiniumZ Item = 372
	ItemSteeliumZ Item = 373
	ItemFairiumZ Item = 374
	ItemPikaniumZ Item = 375
	ItemEeviumZ Item = 376
	ItemSnorliumZ Item = 377
	ItemMewniumZ Item = 378
	ItemDecidiumZ Item = 379
	ItemInciniumZ Item = 380
	ItemPrimariumZ Item = 381
	ItemLycaniumZ Item = 382
	ItemMimikiumZ Item = 383
	ItemKommoniumZ Item = 384
	ItemTapuniumZ Item = 385
	ItemSolganiumZ Item = 386
	ItemLunaliumZ Item = 387
	ItemMarshadiumZ Item = 388
	ItemAloraichiumZ Item = 389
	ItemPikashuniumZ Item = 390
	ItemUltranecroziumZ Item = 391

	// Species-specific Held Items
	ItemLightBall Item = 392
	ItemLeek Item = 393
	ItemStick Item = ItemLeek // Pre-Gen VIII name
	ItemThickClub Item = 394
	ItemLuckyPunch Item = 395
	ItemMetalPowder Item = 396
	ItemQuickPowder Item = 397
	ItemDeepSeaScale Item = 398
	ItemDeepseascale Item = ItemDeepSeaScale // Pre-Gen VI name
	ItemDeepSeaTooth Item = 399
	ItemDeepseatooth Item = ItemDeepSeaTooth // Pre-Gen VI name
	ItemSoulDew Item = 400
	ItemAdamantOrb Item = 401
	ItemLustrousOrb Item = 402
	ItemGriseousOrb Item = 403

	// Incenses
	ItemSeaIncense Item = 404
	ItemLaxIncense Item = 405
	ItemOddIncense Item = 406
	ItemRockIncense Item = 407
	ItemFullIncense Item = 408
	ItemWaveIncense Item = 409
	ItemRoseIncense Item = 410
	ItemLuckIncense Item = 411
	ItemPureIncense Item = 412

	// Contest Scarves
	ItemRedScarf Item = 413
	ItemBlueScarf Item = 414
	ItemPinkScarf Item = 415
	ItemGreenScarf Item = 416
	ItemYellowScarf Item = 417

	// EV Gain Modifiers
	ItemMachoBrace Item = 418
	ItemPowerWeight Item = 419
	ItemPowerBracer Item = 420
	ItemPowerBelt Item = 421
	ItemPowerLens Item = 422
	ItemPowerBand Item = 423
	ItemPowerAnklet Item = 424

	// Type-boosting Held Items
	ItemSilkScarf Item = 425
	ItemCharcoal Item = 426
	ItemMysticWater Item = 427
	ItemMagnet Item = 428
	ItemMiracleSeed Item = 429
	ItemNeverMeltIce Item = 430
	ItemNevermeltice Item = ItemNeverMeltIce // Pre-Gen VI name
	ItemBlackBelt Item = 431
	ItemBlackbelt Item = ItemBlackBelt // Gen II name
	ItemPoisonBarb Item = 432
	ItemSoftSand Item = 433
	ItemSharpBeak Item = 434
	ItemTwistedSpoon Item = 435
	ItemTwistedspoon Item = ItemTwistedSpoon // Pre-Gen VI name
	ItemSilverPowder Item = 436
	ItemSilverpowder Item = ItemSilverPowder // Pre-Gen VI name
	ItemHardStone Item = 437
	ItemSpellTag Item = 438
	ItemDragonFang Item = 439
	ItemBlackGlasses Item = 440
	ItemBlackglasses Item = ItemBlackGlasses // Pre-Gen VI name
	ItemMetalCoat Item = 441

	// Choice Items
	ItemChoiceBand Item = 442
	ItemChoiceSpecs Item = 443
	ItemChoiceScarf Item = 444

	// Status Orbs
	ItemFlameOrb Item = 445
	ItemToxicOrb Item = 446

	// Weather Rocks
	ItemDampRock Item = 447
	ItemHeatRock Item = 448
	ItemSmoothRock Item = 449
	ItemIcyRock Item = 450

	// Terrain Seeds
	ItemElectricSeed Item = 451
	ItemPsychicSeed Item = 452
	ItemMistySeed Item = 453
	ItemGrassySeed Item = 454

	// Type-activated Stat Modifiers
	ItemAbsorbBulb Item = 455
	ItemCellBattery Item = 456
	ItemLuminousMoss Item = 457
	ItemSnowball Item = 458

	// Misc. Held Items
	ItemBrightPowder Item = 459
	ItemBrightpowder Item = ItemBrightPowder // Pre-Gen VI name
	ItemWhiteHerb Item = 460
	ItemExpShare Item = 461
	ItemExpAll Item = ItemExpShare // Gen I name
	ItemQuickClaw Item = 462
	ItemSootheBell Item = 463
	ItemMentalHerb Item = 464
	ItemKingsRock Item = 465
	ItemAmuletCoin Item = 466
	ItemCleanseTag Item = 467
	ItemSmokeBall Item = 468
	ItemFocusBand Item = 469
	ItemLuckyEgg Item = 470
	ItemScopeLens Item = 471
	ItemLeftovers Item = 472
	ItemShellBell Item = 473
	ItemWideLens Item = 474
	ItemMuscleBand Item = 475
	ItemWiseGlasses Item = 476
	ItemExpertBelt Item = 477
	ItemLightClay Item = 478
	ItemLifeOrb Item = 479
	ItemPowerHerb Item = 480
	ItemFocusSash Item = 481
	ItemZoomLens Item = 482
	ItemMetronome Item = 483
	ItemIronBall Item = 484
	ItemLaggingTail Item = 485
	ItemDestinyKnot Item = 486
	ItemBlackSludge Item = 487
	ItemGripClaw Item = 488
	ItemStickyBarb Item = 489
	ItemShedShell Item = 490
	ItemBigRoot Item = 491
	ItemRazorClaw Item = 492
	ItemRazorFang Item = 493
	ItemEviolite Item = 494
	ItemFloatStone Item = 495
	ItemRockyHelmet Item = 496
	ItemAirBalloon Item = 497
	ItemRedCard Item = 498
	ItemRingTarget Item = 499
	ItemBindingBand Item = 500
	ItemEjectButton Item = 501
	ItemWeaknessPolicy Item = 502
	ItemAssaultVest Item = 503
	ItemSafetyGoggles Item = 504
	ItemAdrenalineOrb Item = 505
	ItemTerrainExtender Item = 506
	ItemProtectivePads Item = 507
	ItemThroatSpray Item = 508
	ItemEjectPack Item = 509
	ItemHeavyDutyBoots Item = 510
	ItemBlunderPolicy Item = 511
	ItemRoomService Item = 512
	ItemUtilityUmbrella Item = 513

	// Berries
	FirstBerryIndex Item = 514
	ItemCheriBerry Item = FirstBerryIndex
	ItemChestoBerry Item = 515
	ItemPechaBerry Item = 516
	ItemRawstBerry Item = 517
	ItemAspearBerry Item = 518
	ItemLeppaBerry Item = 519
	ItemOranBerry Item = 520
	ItemPersimBerry Item = 521
	ItemLumBerry Item = 522
	ItemSitrusBerry Item = 523
	ItemFigyBerry Item = 524
	ItemWikiBerry Item = 525
	ItemMagoBerry Item = 526
	ItemAguavBerry Item = 527
	ItemIapapaBerry Item = 528
	ItemRazzBerry Item = 529
	ItemBlukBerry Item = 530
	ItemNanabBerry Item = 531
	ItemWepearBerry Item = 532
	ItemPinapBerry Item = 533
	ItemPomegBerry Item = 534
	ItemKelpsyBerry Item = 535
	ItemQualotBerry Item = 536
	ItemHondewBerry Item = 537
	ItemGrepaBerry Item = 538
	ItemTamatoBerry Item = 539
	ItemCornnBerry Item = 540
	ItemMagostBerry Item = 541
	ItemRabutaBerry Item = 542
	ItemNomelBerry Item = 543
	ItemSpelonBerry Item = 544
	ItemPamtreBerry Item = 545
	ItemWatmelBerry Item = 546
	ItemDurinBerry Item = 547
	ItemBelueBerry Item = 548
	ItemChilanBerry Item = 549
	ItemOccaBerry Item = 550
	ItemPasshoBerry Item = 551
	ItemWacanBerry Item = 552
	ItemRindoBerry Item = 553
	ItemYacheBerry Item = 554
	ItemChopleBerry Item = 555
	ItemKebiaBerry Item = 556
	ItemShucaBerry Item = 557
	ItemCobaBerry Item = 558
	ItemPayapaBerry Item = 559
	ItemTangaBerry Item = 560
	ItemChartiBerry Item = 561
	ItemKasibBerry Item = 562
	ItemHabanBerry Item = 563
	ItemColburBerry Item = 564
	ItemBabiriBerry Item = 565
	ItemRoseliBerry Item = 566
	ItemLiechiBerry Item = 567
	ItemGanlonBerry Item = 568
	ItemSalacBerry Item = 569
	ItemPetayaBerry Item = 570
	ItemApicotBerry Item = 571
	ItemLansatBerry Item = 572
	ItemStarfBerry Item = 573
	ItemEnigmaBerry Item = 574
	ItemMicleBerry Item = 575
	ItemCustapBerry Item = 576
	ItemJabocaBerry Item = 577
	ItemRowapBerry Item = 578
	ItemKeeBerry Item = 579
	ItemMarangaBerry Item = 580
	ItemEnigmaBerryEReader Item = 581
	LastBerryIndex Item = ItemEnigmaBerryEReader

	// TMs/HMs
	ItemTM01 Item = 582
	ItemTM02 Item = 583
	ItemTM03 Item = 584
	ItemTM04 Item = 585
	ItemTM05 Item = 586
	ItemTM06 Item = 587
	ItemTM07 Item = 588
	ItemTM08 Item = 589
	ItemTM09 Item = 590
	ItemTM10 Item = 591
	ItemTM11 Item = 592
	ItemTM12 Item = 593
	ItemTM13 Item = 594
	ItemTM14 Item = 595
	ItemTM15 Item = 596
	ItemTM16 Item = 597
	ItemTM17 Item = 598
	ItemTM18 Item = 599
	ItemTM19 Item = 600
	ItemTM20 Item = 601
	ItemTM21 Item = 602
	ItemTM22 Item = 603
	ItemTM23 Item = 604
	ItemTM24 Item = 605
	ItemTM25 Item = 606
	ItemTM26 Item = 607
	ItemTM27 Item = 608
	ItemTM28 Item = 609
	ItemTM29 Item = 610
	ItemTM30 Item = 611
	ItemTM31 Item = 612
	ItemTM32 Item = 613
	ItemTM33 Item = 614
	ItemTM34 Item = 615
	ItemTM35 Item = 616
	ItemTM36 Item = 617
	ItemTM37 Item = 618
	ItemTM38 Item = 619
	ItemTM39 Item = 620
	ItemTM40 Item = 621
	ItemTM41 Item = 622
	ItemTM42 Item = 623
	ItemTM43 Item = 624
	ItemTM44 Item = 625
	ItemTM45 Item = 626
	ItemTM46 Item = 627
	ItemTM47 Item = 628
	ItemTM48 Item = 629
	ItemTM49 Item = 630
	ItemTM50 Item = 631
	ItemTM51 Item = 632
	ItemTM52 Item = 633
	ItemTM53 Item = 634
	ItemTM54 Item = 635
	ItemTM55 Item = 636
	ItemTM56 Item = 637
	ItemTM57 Item = 638
	ItemTM58 Item = 639
	ItemTM59 Item = 640
	ItemTM60 Item = 641
	ItemTM61 Item = 642
	ItemTM62 Item = 643
	ItemTM63 Item = 644
	ItemTM64 Item = 645
	ItemTM65 Item = 646
	ItemTM66 Item = 647
	ItemTM67 Item = 648
	ItemTM68 Item = 649
	ItemTM69 Item = 650
	ItemTM70 Item = 651
	ItemTM71 Item = 652
	ItemTM72 Item = 653
	ItemTM73 Item = 654
	ItemTM74 Item = 655
	ItemTM75 Item = 656
	ItemTM76 Item = 657
	ItemTM77 Item = 658
	ItemTM78 Item = 659
	ItemTM79 Item = 660
	ItemTM80 Item = 661
	ItemTM81 Item = 662
	ItemTM82 Item = 663
	ItemTM83 Item = 664
	ItemTM84 Item = 665
	ItemTM85 Item = 666
	ItemTM86 Item = 667
	ItemTM87 Item = 668
	ItemTM88 Item = 669
	ItemTM89 Item = 670
	ItemTM90 Item = 671
	ItemTM91 Item = 672
	ItemTM92 Item = 673
	ItemTM93 Item = 674
	ItemTM94 Item = 675
	ItemTM95 Item = 676
	ItemTM96 Item = 677
	ItemTM97 Item = 678
	ItemTM98 Item = 679
	ItemTM99 Item = 680
	ItemTM100 Item = 681

	ItemHM01 Item = 682
	ItemHM02 Item = 683
	ItemHM03 Item = 684
	ItemHM04 Item = 685
	ItemHM05 Item = 686
	ItemHM06 Item = 687
	ItemHM07 Item = 688
	ItemHM08 Item = 689

	// TM/HM move aliases (expanded from include/constants/tms_hms.h)
	ItemTMFocusPunch Item = ItemTM01
	ItemTMDragonClaw Item = ItemTM02
	ItemTMWaterPulse Item = ItemTM03
	ItemTMCalmMind Item = ItemTM04
	ItemTMRoar Item = ItemTM05
	ItemTMToxic Item = ItemTM06
	ItemTMHail Item = ItemTM07
	ItemTMBulkUp Item = ItemTM08
	ItemTMBulletSeed Item = ItemTM09
	ItemTMHiddenPower Item = ItemTM10
	ItemTMSunnyDay Item = ItemTM11
	ItemTMTaunt Item = ItemTM12
	ItemTMIceBeam Item = ItemTM13
	ItemTMBlizzard Item = ItemTM14
	ItemTMHyperBeam Item = ItemTM15
	ItemTMLightScreen Item = ItemTM16
	ItemTMProtect Item = ItemTM17
	ItemTMRainDance Item = ItemTM18
	ItemTMGigaDrain Item = ItemTM19
	ItemTMSafeguard Item = ItemTM20
	ItemTMFrustration Item = ItemTM21
	ItemTMSolarBeam Item = ItemTM22
	ItemTMIronTail Item = ItemTM23
	ItemTMThunderbolt Item = ItemTM24
	ItemTMThunder Item = ItemTM25
	ItemTMEarthquake Item = ItemTM26
	ItemTMReturn Item = ItemTM27
	ItemTMDig Item = ItemTM28
	ItemTMPsychic Item = ItemTM29
	ItemTMShadowBall Item = ItemTM30
	ItemTMBrickBreak Item = ItemTM31
	ItemTMDoubleTeam Item = ItemTM32
	ItemTMReflect Item = ItemTM33
	ItemTMShockWave Item = ItemTM34
	ItemTMFlamethrower Item = ItemTM35
	ItemTMSludgeBomb Item = ItemTM36
	ItemTMSandstorm Item = ItemTM37
	ItemTMFireBlast Item = ItemTM38
	ItemTMRockTomb Item = ItemTM39
	ItemTMAerialAce Item = ItemTM40
	ItemTMTorment Item = ItemTM41
	ItemTMFacade Item = ItemTM42
	ItemTMSecretPower Item = ItemTM43
	ItemTMRest Item = ItemTM44
	ItemTMAttract Item = ItemTM45
	ItemTMThief Item = ItemTM46
	ItemTMSteelWing Item = ItemTM47
	ItemTMSkillSwap Item = ItemTM48
	ItemTMSnatch Item = ItemTM49
	ItemTMOverheat Item = ItemTM50

	ItemHMCut Item = ItemHM01
	ItemHMFly Item = ItemHM02
	ItemHMSurf Item = ItemHM03
	ItemHMStrength Item = ItemHM04
	ItemHMFlash Item = ItemHM05
	ItemHMRockSmash Item = ItemHM06
	ItemHMWaterfall Item = ItemHM07
	ItemHMDive Item = ItemHM08

	// Charms
	ItemOvalCharm Item = 690
	ItemShinyCharm Item = 691
	ItemCatchingCharm Item = 692
	ItemExpCharm Item = 693

	// Form-changing Key Items
	ItemRotomCatalog Item = 694
	ItemGracidea Item = 695
	ItemRevealGlass Item = 696
	ItemDNASplicers Item = 697
	ItemZygardeCube Item = 698
	ItemPrisonBottle Item = 699
	ItemNSolarizer Item = 700
	ItemNLunarizer Item = 701
	ItemReinsOfUnity Item = 702

	// Battle Mechanic Key Items
	ItemMegaRing Item = 703
	ItemZPowerRing Item = 704
	ItemDynamaxBand Item = 705

	// Misc. Key Items
	ItemBicycle Item = 706
	ItemMachBike Item = 707
	ItemAcroBike Item = 708
	ItemOldRod Item = 709
	ItemGoodRod Item = 710
	ItemSuperRod Item = 711
	ItemDowsingMachine Item = 712
	ItemItemfinder Item = ItemDowsingMachine // Pre-Gen IV name
	ItemDowsingMchn Item = ItemDowsingMachine // Gen IV-V name
	ItemTownMap Item = 713
	ItemVSSeeker Item = 714
	ItemTMCase Item = 715
	ItemBerryPouch Item = 716
	ItemPokemonBoxLink Item = 717
	ItemPokemonBox Item = ItemPokemonBoxLink // Pre-Gen VIII name
	ItemCoinCase Item = 718
	ItemPowderJar Item = 719
	ItemWailmerPail Item = 720
	ItemPokeRadar Item = 721
	ItemPokeblockCase Item = 722
	ItemSootSack Item = 723
	ItemPokeFlute Item = 724
	ItemFameChecker Item = 725
	ItemTeachyTV Item = 726

	// Story Key Items
	ItemSSTicket Item = 727
	ItemEonTicket Item = 728
	ItemMysticTicket Item = 729
	ItemAuroraTicket Item = 730
	ItemOldSeaMap Item = 731
	ItemLetter Item = 732
	ItemDevonParts Item = 733
	ItemDevonGoods Item = ItemDevonParts // Pre-Gen VI name
	ItemGoGoggles Item = 734
	ItemDevonScope Item = 735
	ItemBasementKey Item = 736
	ItemScanner Item = 737
	ItemStorageKey Item = 738
	ItemKeyToRoom1 Item = 739
	ItemRm1Key Item = ItemKeyToRoom1 // Pre-Gen VI name
	ItemKeyToRoom2 Item = 740
	ItemRm2Key Item = ItemKeyToRoom2 // Pre-Gen VI name
	ItemKeyToRoom4 Item = 741
	ItemRm4Key Item = ItemKeyToRoom4 // Pre-Gen VI name
	ItemKeyToRoom6 Item = 742
	ItemRm6Key Item = ItemKeyToRoom6 // Pre-Gen VI name
	ItemMeteorite Item = 743
	ItemMagmaEmblem Item = 744
	ItemContestPass Item = 745
	ItemParcel Item = 746
	ItemOaksParcel Item = ItemParcel // Pre-Gen IV name
	ItemSecretKey Item = 747
	ItemBikeVoucher Item = 748
	ItemGoldTeeth Item = 749
	ItemCardKey Item = 750
	ItemLiftKey Item = 751
	ItemSilphScope Item = 752
	ItemTriPass Item = 753
	ItemRainbowPass Item = 754
	ItemTea Item = 755
	ItemRuby Item = 756
	ItemSapphire Item = 757

	// GEN IX ITEMS
	ItemAbilityShield Item = 758
	ItemClearAmulet Item = 759
	ItemPunchingGlove Item = 760
	ItemCovertCloak Item = 761
	ItemLoadedDice Item = 762
	ItemAuspiciousArmor Item = 763
	ItemBoosterEnergy Item = 764
	ItemBigBambooShoot Item = 765
	ItemGimmighoulCoin Item = 766
	ItemLeadersCrest Item = 767
	ItemMaliciousArmor Item = 768
	ItemMirrorHerb Item = 769
	ItemScrollOfDarkness Item = 770
	ItemScrollOfWaters Item = 771
	ItemTeraOrb Item = 772
	ItemTinyBambooShoot Item = 773

	ItemBugTeraShard Item = 774
	ItemDarkTeraShard Item = 775
	ItemDragonTeraShard Item = 776
	ItemElectricTeraShard Item = 777
	ItemFairyTeraShard Item = 778
	ItemFightingTeraShard Item = 779
	ItemFireTeraShard Item = 780
	ItemFlyingTeraShard Item = 781
	ItemGhostTeraShard Item = 782
	ItemGrassTeraShard Item = 783
	ItemGroundTeraShard Item = 784
	ItemIceTeraShard Item = 785
	ItemNormalTeraShard Item = 786
	ItemPoisonTeraShard Item = 787
	ItemPsychicTeraShard Item = 788
	ItemRockTeraShard Item = 789
	ItemSteelTeraShard Item = 790
	ItemWaterTeraShard Item = 791

	ItemAdamantCrystal Item = 792
	ItemGriseousCore Item = 793
	ItemLustrousGlobe Item = 794

	ItemBlackAugurite Item = 795
	ItemLinkingCord Item = 796
	ItemPeatBlock Item = 797
	ItemBerserkGene Item = 798

	ItemFairyFeather Item = 799
	ItemSyrupyApple Item = 800
	ItemUnremarkableTeacup Item = 801
	ItemMasterpieceTeacup Item = 802
	ItemCornerstoneMask Item = 803
	ItemWellspringMask Item = 804
	ItemHearthflameMask Item = 805
	ItemHealthMochi Item = 806
	ItemMuscleMochi Item = 807
	ItemResistMochi Item = 808
	ItemGeniusMochi Item = 809
	ItemCleverMochi Item = 810
	ItemSwiftMochi Item = 811
	ItemFreshStartMochi Item = 812
	ItemGlimmeringCharm Item = 813
	ItemMetalAlloy Item = 814
	ItemStellarTeraShard Item = 815

	ItemJubilifeMuffin Item = 816
	ItemRemedy Item = 817
	ItemFineRemedy Item = 818
	ItemSuperbRemedy Item = 819
	ItemAuxEvasion Item = 820
	ItemAuxGuard Item = 821
	ItemAuxPower Item = 822
	ItemAuxPowerguard Item = 823
	ItemChoiceDumpling Item = 824
	ItemSwapSnack Item = 825
	ItemTwiceSpicedRadish Item = 826
	ItemPokeshiDoll Item = 827

	ItemStrangeBall Item = 828

	// Legends Z-A Mega Stones
	ItemClefablite Item = 829
	ItemVictreebelite Item = 830
	ItemStarminite Item = 831
	ItemDragoninite Item = 832
	ItemMeganiumite Item = 833
	ItemFeraligite Item = 834
	ItemSkarmorite Item = 835
	ItemFroslassite Item = 836
	ItemEmboarite Item = 837
	ItemExcadrite Item = 838
	ItemScolipite Item = 839
	ItemScraftinite Item = 840
	ItemEelektrossite Item = 841
	ItemChandelurite Item = 842
	ItemChesnaughtite Item = 843
	ItemDelphoxite Item = 844
	ItemGreninjite Item = 845
	ItemPyroarite Item = 846
	ItemFloettite Item = 847
	ItemMalamarite Item = 848
	ItemBarbaracite Item = 849
	ItemDragalgite Item = 850
	ItemHawluchanite Item = 851
	ItemZygardite Item = 852
	ItemDrampanite Item = 853
	ItemFalinksite Item = 854

	// Legends Z-A: Mega Dimension DLC Mega Stones
	ItemHeatranite Item = 855
	ItemDarkranite Item = 856
	ItemZeraorite Item = 857
	ItemRaichuniteX Item = 858
	ItemRaichuniteY Item = 859
	ItemChimechite Item = 860
	ItemAbsoliteZ Item = 861
	ItemStaraptite Item = 862
	ItemGarchompiteZ Item = 863
	ItemLucarioniteZ Item = 864
	ItemGolurkite Item = 865
	ItemMeowsticite Item = 866
	ItemCrabominite Item = 867
	ItemGolisopite Item = 868
	ItemMagearnite Item = 869
	ItemScovillainite Item = 870
	ItemBaxcalibrite Item = 871
	ItemTatsugirinite Item = 872
	ItemGlimmoranite Item = 873

	ItemsCount Item = 874
	ItemFieldArrow Item = ItemsCount

	// A special item id associated with "Cancel"/"Exit" etc. in a list of items or decorations.
	// Its icon is defined at ItemsCount as the "return to field" arrow.
	ItemListEnd Item = 0xFFFF
)

// ConfuseBerryHealFraction devuelve el denominador de curación (1/N del HP máximo) de las bayas que confunden
// según la generación configurada en B_CONFUSE_BERRIES_HEAL (Gen8+ -> 3, Gen7 -> 2, Gen6 o menor -> 8).
func ConfuseBerryHealFraction(confuseBerriesHealGen Gen) uint8 {
	switch {
	case confuseBerriesHealGen >= Gen8:
		return 3
	case confuseBerriesHealGen == Gen7:
		return 2
	default:
		return 8
	}
}

// ConfuseBerryHPFraction devuelve el denominador del umbral de HP (1/N del HP máximo) para activar bayas que confunden
// según la generación configurada en B_CONFUSE_BERRIES_HEAL (Gen7+ -> 4, Gen6 o menor -> 2).
func ConfuseBerryHPFraction(confuseBerriesHealGen Gen) uint8 {
	if confuseBerriesHealGen >= Gen7 {
		return 4
	}
	return 2
}

// Range of berries given out by various NPCs.
const (
	FirstBerryMasterBerry     = ItemPomegBerry
	LastBerryMasterBerry      = ItemNomelBerry
	FirstBerryMasterWifeBerry = ItemCheriBerry
	LastBerryMasterWifeBerry  = ItemSitrusBerry
	FirstKiriBerry            = ItemPomegBerry
	LastKiriBerry             = ItemNomelBerry
	FirstRoute114ManBerry     = ItemRazzBerry
	LastRoute114ManBerry      = ItemPinapBerry

	NumBerryMasterBerries        = LastBerryMasterBerry - FirstBerryMasterBerry + 1
	NumBerryMasterBerriesSkipped = FirstBerryMasterBerry - FirstBerryIndex
	NumBerryMasterWifeBerries    = LastBerryMasterWifeBerry - FirstBerryMasterWifeBerry + 1
	NumKiriBerries               = LastKiriBerry - FirstKiriBerry + 1
	NumKiriBerriesSkipped        = FirstKiriBerry - FirstBerryIndex
	NumRoute114ManBerries        = LastRoute114ManBerry - FirstRoute114ManBerry + 1
	NumRoute114ManBerriesSkipped = FirstRoute114ManBerry - FirstBerryIndex
)

// ItemToBerry convierte un Item de baya a su índice 1-based de baya.
func ItemToBerry(itemID Item) uint8 {
	return uint8((itemID - FirstBerryIndex) + 1)
}

// ItemToMail convierte un Item de carta a su índice 0-based de carta.
func ItemToMail(itemID Item) uint8 {
	return uint8(itemID - FirstMailIndex)
}

// MailNone indica ausencia de carta equipada.
const MailNone uint8 = 0xFF

// ItemToMulch convierte un Item de abono (Mulch) a su índice 1-based.
func ItemToMulch(itemID Item) uint8 {
	return uint8((itemID - ItemGrowthMulch) + 1)
}

// Capacidades de inventario y dígitos de visualización.
const (
	MaxBagItemCapacity        = 999
	MaxPCItemCapacity         = 999
	MaxPyramidBagItemCapacity = 99 // Values higher than 255 require free SaveBlock2 space.

	MaxItemDigits        = 3 // (MaxBagItemCapacity > 99) ? 3 : 2
	MaxPyramidItemDigits = 2 // (MaxPyramidBagItemCapacity > 99) ? 3 : 2
)

// RodType representa los IDs secundarios de las cañas de pescar.
type RodType uint8

const (
	OldRod RodType = iota
	GoodRod
	SuperRod
)

// BikeType representa los IDs secundarios de las bicicletas.
type BikeType uint8

const (
	MachBike BikeType = iota
	AcroBike
	StandardBike
)

// ExpCandyParam representa los parámetros de los Caramelos Experiencia.
type ExpCandyParam uint8

const (
	Exp100 ExpCandyParam = iota + 1
	Exp800
	Exp3000
	Exp10000
	Exp30000
)

// ItemType identifica el callback/contexto de uso de un objeto.
type ItemType uint8

const (
	ItemUseMail ItemType = iota
	ItemUsePartyMenu
	ItemUseField
	ItemUsePBlockCase
	ItemUseBagMenu // No exit callback, stays in bag menu
	ItemUsePartyMenuMoves
	ItemUseBattler // Auto-select in Singles but lets you choose from party menu in Doubles
)

// EffectItem identifica los IDs de script de batalla para efectos de objeto (deben ser distintos de cero).
type EffectItem uint8

const (
	EffectItemRestoreHP EffectItem = iota + 1 // needs to be non-zero
	EffectItemCureStatus
	EffectItemHealAndCureStatus
	EffectItemIncreaseStat
	EffectItemSetMist
	EffectItemSetFocusEnergy
	EffectItemEscape
	EffectItemThrowBall
	EffectItemRevive
	EffectItemRestorePP
	EffectItemIncreaseAllStats
	EffectItemUsePokeFlute
)

const EffectItemEnigmaBerryEReader = EffectItemRestoreHP // dummy constant