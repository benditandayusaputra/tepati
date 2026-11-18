package demo

import (
	"fmt"

	"github.com/google/uuid"

	jastipusecase "github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

const (
	hourMinutes        = 60
	finishedOpensDay   = 10
	finishedFriendDay  = 11
	finishedCancelDay  = 12
	finishedCloseDay   = 13
	finishedShopDay    = 14
	finishedShipDay    = 15
	finishedArriveDay  = 16
	finishedReceiveDay = 17
	finishedLatestDay  = 18
	shoppingOpensDay   = 24
	shoppingFriendDay  = 25
	shoppingCloseDay   = 27
	shoppingShopDay    = 28
	shoppingEndsAfter  = 1
	shoppingArrives    = 3
	shoppingLatest     = 5
	reviewComment      = "Strudelnya masih hangat dan dikemas rapi. Terima kasih."
	reviewReply        = "Terima kasih, Mas Dimas. Sampai jumpa di sesi berikutnya."
	cancelReason       = "Jadwal pulang kampung batal, jadi tidak jadi titip."
	shippingCourier    = "JNE"
	shippingNumber     = "JNE0012345678"
)

func (s *seeder) finishedPlan() sessionPlan {
	return sessionPlan{
		title: "Jastip oleh-oleh Batu ke Surabaya", description: "Apel, keripik, dan strudel dari Batu, dikirim ke Surabaya dan Jakarta.",
		created: s.dayAt(finishedOpensDay, 9*hourMinutes), deadline: s.dayAt(finishedCloseDay, 20*hourMinutes), shopStart: s.dayAt(finishedShopDay, 8*hourMinutes),
		shopEnd: s.dayAt(finishedShopDay, 17*hourMinutes), arriveFrom: s.dayAt(finishedArriveDay, 8*hourMinutes), arriveTo: s.dayAt(finishedLatestDay, 20*hourMinutes),
		approvalMinutes: approvalMinutes,
	}
}

func (s *seeder) finishedSession() error {
	session, err := s.openSession(s.finishedPlan())
	if err != nil {
		return err
	}
	s.at(finishedOpensDay, 10*hourMinutes)
	dimasOrder, err := s.orderPaid(session, s.cast.buyer, []int64{2, 3, 1})
	if err != nil {
		return err
	}
	s.at(finishedFriendDay, 9*hourMinutes)
	if err := s.cancelWithRefund(session); err != nil {
		return err
	}
	if err := s.movePhase(s.dayAt(finishedCloseDay, 20*hourMinutes), session.id, s.Services.Jastip.CloseAtDeadline); err != nil {
		return err
	}
	if err := s.movePhase(s.dayAt(finishedShopDay, 8*hourMinutes), session.id, s.Services.Jastip.StartShopping); err != nil {
		return err
	}
	s.at(finishedShopDay, 10*hourMinutes)
	for position := range 3 {
		if err := s.shop(shopping{orderID: dimasOrder, position: position, isBought: true, percent: wholePercent}); err != nil {
			return err
		}
	}
	if err := s.movePhase(s.dayAt(finishedShopDay, 17*hourMinutes), session.id, s.Services.Jastip.FinishShopping); err != nil {
		return err
	}
	return s.deliverOrder(dimasOrder)
}

func (s *seeder) cancelWithRefund(session openedSession) error {
	orderID, err := s.orderPaid(session, s.cast.friend, []int64{0, 0, 2})
	if err != nil {
		return err
	}
	s.at(finishedCancelDay, 9*hourMinutes)
	err = s.Services.Jastip.CancelOrder(s.ctx, signerOf(s.cast.friend), jastipusecase.CancelInput{OrderID: orderID, Reason: cancelReason})
	if err != nil {
		return fmt.Errorf("cancel jastip order: %w", err)
	}
	s.at(finishedCancelDay, 15*hourMinutes)
	proof, err := s.evidence(s.cast.jastiper.userID)
	if err != nil {
		return err
	}
	refundID, err := s.Services.Jastip.RecordRefund(s.ctx, s.jastiper(), jastipusecase.PaymentInput{OrderID: orderID, Method: transferMethod, ProofFileID: &proof})
	if err != nil {
		return fmt.Errorf("record jastip refund: %w", err)
	}
	s.at(finishedCancelDay, 18*hourMinutes)
	if err := s.Services.Jastip.ConfirmRefund(s.ctx, jastipusecase.Actor{UserID: s.cast.friend}, refundID); err != nil {
		return fmt.Errorf("confirm jastip refund: %w", err)
	}
	return nil
}

func (s *seeder) deliverOrder(orderID uuid.UUID) error {
	buyer := jastipusecase.Actor{UserID: s.cast.buyer}
	s.at(finishedShopDay, 19*hourMinutes)
	if err := s.Services.Jastip.IssueBill(s.ctx, s.jastiper(), orderID, billShipping); err != nil {
		return fmt.Errorf("issue jastip bill: %w", err)
	}
	s.at(finishedShopDay, 20*hourMinutes)
	if err := s.Services.Jastip.ApproveBill(s.ctx, buyer, orderID); err != nil {
		return fmt.Errorf("approve jastip bill: %w", err)
	}
	s.at(finishedShopDay, 21*hourMinutes)
	if err := s.payConfirmed(s.cast.buyer, orderID); err != nil {
		return err
	}
	s.at(finishedShipDay, 9*hourMinutes)
	if err := s.Services.Jastip.Ship(s.ctx, s.jastiper(), orderID, shippingCourier, shippingNumber); err != nil {
		return fmt.Errorf("ship jastip order: %w", err)
	}
	s.at(finishedReceiveDay, 15*hourMinutes)
	if err := s.Services.Jastip.Receive(s.ctx, buyer, orderID); err != nil {
		return fmt.Errorf("receive jastip order: %w", err)
	}
	return s.reviewOrder(orderID)
}

func (s *seeder) reviewOrder(orderID uuid.UUID) error {
	s.at(finishedReceiveDay, 16*hourMinutes)
	review := jastipusecase.Review{Rating: excellentRating, Comment: reviewComment}
	if err := s.Services.Jastip.ReviewOrder(s.ctx, jastipusecase.Actor{UserID: s.cast.buyer}, orderID, review); err != nil {
		return fmt.Errorf("review jastip order: %w", err)
	}
	s.at(finishedReceiveDay, 19*hourMinutes)
	if err := s.Services.Jastip.ReplyReview(s.ctx, s.jastiper(), orderID, reviewReply); err != nil {
		return fmt.Errorf("reply jastip review: %w", err)
	}
	return nil
}

func (s *seeder) shoppingPlan() sessionPlan {
	return sessionPlan{
		title: "Jastip Malang ke Jakarta akhir bulan", description: "Titip oleh-oleh Malang untuk dibawa pulang ke Jakarta.",
		created: s.dayAt(shoppingOpensDay, 9*hourMinutes), deadline: s.dayAt(shoppingCloseDay, 12*hourMinutes), shopStart: s.dayAt(shoppingShopDay, 8*hourMinutes),
		shopEnd: s.dayAt(historyDays+shoppingEndsAfter, 18*hourMinutes), arriveFrom: s.dayAt(historyDays+shoppingArrives, 8*hourMinutes),
		arriveTo: s.dayAt(historyDays+shoppingLatest, 20*hourMinutes), approvalMinutes: approvalDayMinutes,
	}
}

func (s *seeder) shoppingSession() error {
	session, err := s.openSession(s.shoppingPlan())
	if err != nil {
		return err
	}
	s.at(shoppingOpensDay, 10*hourMinutes)
	dimasOrder, err := s.orderPaid(session, s.cast.buyer, []int64{2, 0, 1})
	if err != nil {
		return err
	}
	s.at(shoppingFriendDay, 9*hourMinutes)
	friendOrder, err := s.orderPaid(session, s.cast.friend, []int64{1, 2, 0})
	if err != nil {
		return err
	}
	if err := s.movePhase(s.dayAt(shoppingCloseDay, 12*hourMinutes), session.id, s.Services.Jastip.CloseAtDeadline); err != nil {
		return err
	}
	if err := s.movePhase(s.dayAt(shoppingShopDay, 8*hourMinutes), session.id, s.Services.Jastip.StartShopping); err != nil {
		return err
	}
	return s.shopHalfway(dimasOrder, friendOrder)
}

func (s *seeder) shopHalfway(dimasOrder, friendOrder uuid.UUID) error {
	s.at(shoppingShopDay, 10*hourMinutes)
	steps := []shopping{
		{orderID: friendOrder, position: 0, isBought: false},
		{orderID: friendOrder, position: 1, isBought: true, percent: wholePercent},
		{orderID: dimasOrder, position: 0, isBought: true, percent: wholePercent},
	}
	for _, step := range steps {
		if err := s.shop(step); err != nil {
			return err
		}
	}
	s.Clock.Set(s.Today.Add(-billLead))
	if err := s.Services.Jastip.IssueBill(s.ctx, s.jastiper(), friendOrder, lateBillShipping); err != nil {
		return fmt.Errorf("issue jastip bill: %w", err)
	}
	s.Clock.Set(s.Today.Add(-approvalLead))
	return s.shop(shopping{orderID: dimasOrder, position: 1, isBought: true, percent: overCapPercent})
}
