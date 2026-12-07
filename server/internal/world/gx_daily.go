package world

import (
	"fmt"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

// gxDailyPoints is the GX daily login reward in cash points.
const gxDailyPoints = 100

// claimDailyReward grants the account's reward for today (server time) once.
func (s *Session) claimDailyReward() {
	s.dailyReward = 0
	if !gxEventsEnabled || s.accountID == 0 {
		return
	}
	balance, granted, err := db.ClaimDailyReward(uint32(s.accountID), time.Now().Format("2006-01-02"), gxDailyPoints)
	if err != nil {
		s.log.Printf("GX daily reward: %v", err)
		return
	}
	if granted {
		s.points, s.dailyReward = balance, gxDailyPoints
	}
}

// sendDailyRewardNotice tells the player about today's reward once in game.
func (s *Session) sendDailyRewardNotice() {
	if s.dailyReward == 0 {
		return
	}
	w := packet.New(packet.Opcode(proto.GXServerNotice))
	writeChatText(w, fmt.Sprintf("[GX] Daily reward: +%d cash points. See you tomorrow!", s.dailyReward))
	s.send(w.MustFinish(), "GX daily reward notice")
	s.dailyReward = 0
}
