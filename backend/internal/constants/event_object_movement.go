// PBH Ref: include/constants/event_object_movement.h
package constants

type MovementType uint8

const (
	MovementTypeNone                                MovementType = iota // 0x00
	MovementTypeLookAround                                              // 0x01
	MovementTypeWanderAround                                            // 0x02
	MovementTypeWanderUpAndDown                                         // 0x03
	MovementTypeWanderDownAndUp                                         // 0x04
	MovementTypeWanderLeftAndRight                                      // 0x05
	MovementTypeWanderRightAndLeft                                      // 0x06
	MovementTypeFaceUp                                                  // 0x07
	MovementTypeFaceDown                                                // 0x08
	MovementTypeFaceLeft                                                // 0x09
	MovementTypeFaceRight                                               // 0x0A
	MovementTypePlayer                                                  // 0x0B
	MovementTypeBerryTreeGrowth                                         // 0x0C
	MovementTypeFaceDownAndUp                                           // 0x0D
	MovementTypeFaceLeftAndRight                                        // 0x0E
	MovementTypeFaceUpAndLeft                                           // 0x0F
	MovementTypeFaceUpAndRight                                          // 0x10
	MovementTypeFaceDownAndLeft                                         // 0x11
	MovementTypeFaceDownAndRight                                        // 0x12
	MovementTypeFaceDownUpAndLeft                                       // 0x13
	MovementTypeFaceDownUpAndRight                                      // 0x14
	MovementTypeFaceUpLeftAndRight                                      // 0x15
	MovementTypeFaceDownLeftAndRight                                    // 0x16
	MovementTypeRotateCounterclockwise                                  // 0x17
	MovementTypeRotateClockwise                                         // 0x18
	MovementTypeWalkUpAndDown                                           // 0x19
	MovementTypeWalkDownAndUp                                           // 0x1A
	MovementTypeWalkLeftAndRight                                        // 0x1B
	MovementTypeWalkRightAndLeft                                        // 0x1C
	MovementTypeWalkSequenceUpRightLeftDown                             // 0x1D
	MovementTypeWalkSequenceRightLeftDownUp                             // 0x1E
	MovementTypeWalkSequenceDownUpRightLeft                             // 0x1F
	MovementTypeWalkSequenceLeftDownUpRight                             // 0x20
	MovementTypeWalkSequenceUpLeftRightDown                             // 0x21
	MovementTypeWalkSequenceLeftRightDownUp                             // 0x22
	MovementTypeWalkSequenceDownUpLeftRight                             // 0x23
	MovementTypeWalkSequenceRightDownUpLeft                             // 0x24
	MovementTypeWalkSequenceLeftUpDownRight                             // 0x25
	MovementTypeWalkSequenceUpDownRightLeft                             // 0x26
	MovementTypeWalkSequenceRightLeftUpDown                             // 0x27
	MovementTypeWalkSequenceDownRightLeftUp                             // 0x28
	MovementTypeWalkSequenceRightUpDownLeft                             // 0x29
	MovementTypeWalkSequenceUpDownLeftRight                             // 0x2A
	MovementTypeWalkSequenceLeftRightUpDown                             // 0x2B
	MovementTypeWalkSequenceDownLeftRightUp                             // 0x2C
	MovementTypeWalkSequenceUpLeftDownRight                             // 0x2D
	MovementTypeWalkSequenceDownRightUpLeft                             // 0x2E
	MovementTypeWalkSequenceLeftDownRightUp                             // 0x2F
	MovementTypeWalkSequenceRightUpLeftDown                             // 0x30
	MovementTypeWalkSequenceUpRightDownLeft                             // 0x31
	MovementTypeWalkSequenceDownLeftUpRight                             // 0x32
	MovementTypeWalkSequenceLeftUpRightDown                             // 0x33
	MovementTypeWalkSequenceRightDownLeftUp                             // 0x34
	MovementTypeCopyPlayer                                              // 0x35
	MovementTypeCopyPlayerOpposite                                      // 0x36
	MovementTypeCopyPlayerCounterclockwise                              // 0x37
	MovementTypeCopyPlayerClockwise                                     // 0x38
	MovementTypeTreeDisguise                                            // 0x39
	MovementTypeMountainDisguise                                        // 0x3A
	MovementTypeCopyPlayerInGrass                                       // 0x3B
	MovementTypeCopyPlayerOppositeInGrass                               // 0x3C
	MovementTypeCopyPlayerCounterclockwiseInGrass                       // 0x3D
	MovementTypeCopyPlayerClockwiseInGrass                              // 0x3E
	MovementTypeBuried                                                  // 0x3F
	MovementTypeWalkInPlaceDown                                         // 0x40
	MovementTypeWalkInPlaceUp                                           // 0x41
	MovementTypeWalkInPlaceLeft                                         // 0x42
	MovementTypeWalkInPlaceRight                                        // 0x43
	MovementTypeJogInPlaceDown                                          // 0x44
	MovementTypeJogInPlaceUp                                            // 0x45
	MovementTypeJogInPlaceLeft                                          // 0x46
	MovementTypeJogInPlaceRight                                         // 0x47
	MovementTypeRunInPlaceDown                                          // 0x48
	MovementTypeRunInPlaceUp                                            // 0x49
	MovementTypeRunInPlaceLeft                                          // 0x4A
	MovementTypeRunInPlaceRight                                         // 0x4B
	MovementTypeInvisible                                               // 0x4C
	MovementTypeWalkSlowlyInPlaceDown                                   // 0x4D
	MovementTypeWalkSlowlyInPlaceUp                                     // 0x4E
	MovementTypeWalkSlowlyInPlaceLeft                                   // 0x4F
	MovementTypeWalkSlowlyInPlaceRight                                  // 0x50
	MovementTypeFollowPlayer                                            // 0x51
	MovementTypeWanderAroundSlower                                      // 0x52
	NumMovementTypes                                                    // 0x53
)

type MovementAction uint8

const (
	MovementActionFaceDown                           MovementAction = iota // 0x00
	MovementActionFaceUp                                                   // 0x01
	MovementActionFaceLeft                                                 // 0x02
	MovementActionFaceRight                                                // 0x03
	MovementActionWalkSlowDown                                             // 0x04
	MovementActionWalkSlowUp                                               // 0x05
	MovementActionWalkSlowLeft                                             // 0x06
	MovementActionWalkSlowRight                                            // 0x07
	MovementActionWalkNormalDown                                           // 0x08
	MovementActionWalkNormalUp                                             // 0x09
	MovementActionWalkNormalLeft                                           // 0x0A
	MovementActionWalkNormalRight                                          // 0x0B
	MovementActionJump2Down                                                // 0x0C
	MovementActionJump2Up                                                  // 0x0D
	MovementActionJump2Left                                                // 0x0E
	MovementActionJump2Right                                               // 0x0F
	MovementActionDelay1                                                   // 0x10
	MovementActionDelay2                                                   // 0x11
	MovementActionDelay4                                                   // 0x12
	MovementActionDelay8                                                   // 0x13
	MovementActionDelay16                                                  // 0x14
	MovementActionWalkFastDown                                             // 0x15
	MovementActionWalkFastUp                                               // 0x16
	MovementActionWalkFastLeft                                             // 0x17
	MovementActionWalkFastRight                                            // 0x18
	MovementActionWalkInPlaceSlowDown                                      // 0x19
	MovementActionWalkInPlaceSlowUp                                        // 0x1A
	MovementActionWalkInPlaceSlowLeft                                      // 0x1B
	MovementActionWalkInPlaceSlowRight                                     // 0x1C
	MovementActionWalkInPlaceNormalDown                                    // 0x1D
	MovementActionWalkInPlaceNormalUp                                      // 0x1E
	MovementActionWalkInPlaceNormalLeft                                    // 0x1F
	MovementActionWalkInPlaceNormalRight                                   // 0x20
	MovementActionWalkInPlaceFastDown                                      // 0x21
	MovementActionWalkInPlaceFastUp                                        // 0x22
	MovementActionWalkInPlaceFastLeft                                      // 0x23
	MovementActionWalkInPlaceFastRight                                     // 0x24
	MovementActionWalkInPlaceFasterDown                                    // 0x25
	MovementActionWalkInPlaceFasterUp                                      // 0x26
	MovementActionWalkInPlaceFasterLeft                                    // 0x27
	MovementActionWalkInPlaceFasterRight                                   // 0x28
	MovementActionRideWaterCurrentDown                                     // 0x29
	MovementActionRideWaterCurrentUp                                       // 0x2A
	MovementActionRideWaterCurrentLeft                                     // 0x2B
	MovementActionRideWaterCurrentRight                                    // 0x2C
	MovementActionWalkFasterDown                                           // 0x2D
	MovementActionWalkFasterUp                                             // 0x2E
	MovementActionWalkFasterLeft                                           // 0x2F
	MovementActionWalkFasterRight                                          // 0x30
	MovementActionSlideDown                                                // 0x31
	MovementActionSlideUp                                                  // 0x32
	MovementActionSlideLeft                                                // 0x33
	MovementActionSlideRight                                               // 0x34
	MovementActionPlayerRunDown                                            // 0x35
	MovementActionPlayerRunUp                                              // 0x36
	MovementActionPlayerRunLeft                                            // 0x37
	MovementActionPlayerRunRight                                           // 0x38
	MovementActionStartAnimInDirection                                     // 0x39
	MovementActionJumpSpecialDown                                          // 0x3A
	MovementActionJumpSpecialUp                                            // 0x3B
	MovementActionJumpSpecialLeft                                          // 0x3C
	MovementActionJumpSpecialRight                                         // 0x3D
	MovementActionFacePlayer                                               // 0x3E
	MovementActionFaceAwayPlayer                                           // 0x3F
	MovementActionLockFacingDirection                                      // 0x40
	MovementActionUnlockFacingDirection                                    // 0x41
	MovementActionJumpDown                                                 // 0x42
	MovementActionJumpUp                                                   // 0x43
	MovementActionJumpLeft                                                 // 0x44
	MovementActionJumpRight                                                // 0x45
	MovementActionJumpInPlaceDown                                          // 0x46
	MovementActionJumpInPlaceUp                                            // 0x47
	MovementActionJumpInPlaceLeft                                          // 0x48
	MovementActionJumpInPlaceRight                                         // 0x49
	MovementActionJumpInPlaceDownUp                                        // 0x4A
	MovementActionJumpInPlaceUpDown                                        // 0x4B
	MovementActionJumpInPlaceLeftRight                                     // 0x4C
	MovementActionJumpInPlaceRightLeft                                     // 0x4D
	MovementActionFaceOriginalDirection                                    // 0x4E
	MovementActionNurseJoyBowDown                                          // 0x4F
	MovementActionEnableJumpLandingGroundEffect                            // 0x50
	MovementActionDisableJumpLandingGroundEffect                           // 0x51
	MovementActionDisableAnimation                                         // 0x52
	MovementActionRestoreAnimation                                         // 0x53
	MovementActionSetInvisible                                             // 0x54
	MovementActionSetVisible                                               // 0x55
	MovementActionEmoteExclamationMark                                     // 0x56
	MovementActionEmoteQuestionMark                                        // 0x57
	MovementActionEmoteHeart                                               // 0x58
	MovementActionRevealTrainer                                            // 0x59
	MovementActionRockSmashBreak                                           // 0x5A
	MovementActionCutTree                                                  // 0x5B
	MovementActionSetFixedPriority                                         // 0x5C
	MovementActionClearFixedPriority                                       // 0x5D
	MovementActionInitAffineAnim                                           // 0x5E
	MovementActionClearAffineAnim                                          // 0x5F
	MovementActionHideReflection                                           // 0x60
	MovementActionShowReflection                                           // 0x61
	MovementActionWalkDownStartAffine                                      // 0x62
	MovementActionWalkDownAffine                                           // 0x63
	MovementActionAcroWheelieFaceDown                                      // 0x64
	MovementActionAcroWheelieFaceUp                                        // 0x65
	MovementActionAcroWheelieFaceLeft                                      // 0x66
	MovementActionAcroWheelieFaceRight                                     // 0x67
	MovementActionAcroPopWheelieDown                                       // 0x68
	MovementActionAcroPopWheelieUp                                         // 0x69
	MovementActionAcroPopWheelieLeft                                       // 0x6A
	MovementActionAcroPopWheelieRight                                      // 0x6B
	MovementActionAcroEndWheelieFaceDown                                   // 0x6C
	MovementActionAcroEndWheelieFaceUp                                     // 0x6D
	MovementActionAcroEndWheelieFaceLeft                                   // 0x6E
	MovementActionAcroEndWheelieFaceRight                                  // 0x6F
	MovementActionAcroWheelieHopFaceDown                                   // 0x70
	MovementActionAcroWheelieHopFaceUp                                     // 0x71
	MovementActionAcroWheelieHopFaceLeft                                   // 0x72
	MovementActionAcroWheelieHopFaceRight                                  // 0x73
	MovementActionAcroWheelieHopDown                                       // 0x74
	MovementActionAcroWheelieHopUp                                         // 0x75
	MovementActionAcroWheelieHopLeft                                       // 0x76
	MovementActionAcroWheelieHopRight                                      // 0x77
	MovementActionAcroWheelieJumpDown                                      // 0x78
	MovementActionAcroWheelieJumpUp                                        // 0x79
	MovementActionAcroWheelieJumpLeft                                      // 0x7A
	MovementActionAcroWheelieJumpRight                                     // 0x7B
	MovementActionAcroWheelieInPlaceDown                                   // 0x7C
	MovementActionAcroWheelieInPlaceUp                                     // 0x7D
	MovementActionAcroWheelieInPlaceLeft                                   // 0x7E
	MovementActionAcroWheelieInPlaceRight                                  // 0x7F
	MovementActionAcroPopWheelieMoveDown                                   // 0x80
	MovementActionAcroPopWheelieMoveUp                                     // 0x81
	MovementActionAcroPopWheelieMoveLeft                                   // 0x82
	MovementActionAcroPopWheelieMoveRight                                  // 0x83
	MovementActionAcroWheelieMoveDown                                      // 0x84
	MovementActionAcroWheelieMoveUp                                        // 0x85
	MovementActionAcroWheelieMoveLeft                                      // 0x86
	MovementActionAcroWheelieMoveRight                                     // 0x87
	MovementActionAcroEndWheelieMoveDown                                   // 0x88
	MovementActionAcroEndWheelieMoveUp                                     // 0x89
	MovementActionAcroEndWheelieMoveLeft                                   // 0x8A
	MovementActionAcroEndWheelieMoveRight                                  // 0x8B
	MovementActionWalkNormalDiagonalUpLeft                                 // 0x8C
	MovementActionWalkNormalDiagonalUpRight                                // 0x8D
	MovementActionWalkNormalDiagonalDownLeft                               // 0x8E
	MovementActionWalkNormalDiagonalDownRight                              // 0x8F
	MovementActionWalkSlowDiagonalUpLeft                                   // 0x90
	MovementActionWalkSlowDiagonalUpRight                                  // 0x91
	MovementActionWalkSlowDiagonalDownLeft                                 // 0x92
	MovementActionWalkSlowDiagonalDownRight                                // 0x93
	MovementActionLockAnim                                                 // 0x94
	MovementActionUnlockAnim                                               // 0x95
	MovementActionWalkLeftAffine                                           // 0x96
	MovementActionWalkRightAffine                                          // 0x97
	MovementActionLevitate                                                 // 0x98
	MovementActionStopLevitate                                             // 0x99
	MovementActionStopLevitateAtTop                                        // 0x9A
	MovementActionFigure8                                                  // 0x9B
	MovementActionFlyUp                                                    // 0x9C
	MovementActionFlyDown                                                  // 0x9D
	MovementActionEmoteX                                                   // 0x9E
	MovementActionEmoteDoubleExclMark                                      // 0x9F
	MovementActionExitPokeball                                             // 0xA0
	MovementActionEnterPokeball                                            // 0xA1
	MovementActionRunDownSlow                                              // 0xA2 // slow running for rocky stairs
	MovementActionRunUpSlow                                                // 0xA3
	MovementActionRunLeftSlow                                              // 0xA4
	MovementActionRunRightSlow                                             // 0xA5
	MovementActionWalkSlowStairsDown                                       // 0xA6
	MovementActionWalkSlowStairsUp                                         // 0xA7
	MovementActionWalkSlowStairsLeft                                       // 0xA8
	MovementActionWalkSlowStairsRight                                      // 0xA9
	MovementActionSurfStillDown                                            // 0xAA
	MovementActionSurfStillUp                                              // 0xAB
	MovementActionSurfStillLeft                                            // 0xAC
	MovementActionSurfStillRight                                           // 0xAD
	// fast diagonal movement
	MovementActionWalkFastDiagonalUpLeft                                   // 0xAE
	MovementActionWalkFastDiagonalUpRight                                  // 0xAF
	MovementActionWalkFastDiagonalDownLeft                                 // 0xB0
	MovementActionWalkFastDiagonalDownRight                                // 0xB1
	MovementActionSpinDown                                                 // 0xB2
	MovementActionSpinUp                                                   // 0xB3
	MovementActionSpinLeft                                                 // 0xB4
	MovementActionSpinRight                                                // 0xB5

	MovementActionStepEnd MovementAction = 0xFE
	MovementActionNone    MovementAction = 0xFF
)

// IDs for how NPCs that copy player movement should respond.
type CopyMovement uint8

const (
	CopyMoveNone CopyMovement = iota
	CopyMoveFace
	CopyMoveWalk
	CopyMoveWalkFast
	CopyMoveWalkFaster
	CopyMoveSlide
	CopyMoveJumpInPlace
	CopyMoveJump
	CopyMoveJump2
	CopyMoveWalkCollide
	CopyMoveWalkCollideSlow
)