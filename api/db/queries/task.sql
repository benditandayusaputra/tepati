-- name: GetOwnedOrganization :one
SELECT o.id, o.type FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: ListTasks :many
SELECT * FROM (
    SELECT (CASE WHEN d.recorder_org_id = @org_id::uuid THEN 'DROP_WAITING' ELSE 'DROP_REVIEW' END)::text AS kind,
        d.id AS subject_id, d.number,
        (CASE WHEN p.store_org_id = @org_id::uuid THEN c.name ELSE s.name END)::text AS partner_name,
        0::bigint AS amount, (d.received_at + interval '48 hours')::timestamptz AS due_at
    FROM drops d
    JOIN partnerships p ON p.id = d.partnership_id
    JOIN organizations c ON c.id = p.consignor_org_id
    JOIN organizations s ON s.id = p.store_org_id
    WHERE d.status = 'RECORDED' AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
    UNION ALL
    SELECT 'RECEIPT_NEEDED', d.id, d.number, c.name, 0,
        COALESCE(d.arrived_at + interval '48 hours', d.dispatched_at + interval '72 hours')
    FROM drops d
    JOIN partnerships p ON p.id = d.partnership_id
    JOIN organizations c ON c.id = p.consignor_org_id
    WHERE d.status IN ('IN_TRANSIT', 'ARRIVED') AND p.store_org_id = @org_id::uuid
    UNION ALL
    SELECT 'MARK_ARRIVAL', d.id, d.number, s.name, 0, d.dispatched_at + interval '72 hours'
    FROM drops d
    JOIN partnerships p ON p.id = d.partnership_id
    JOIN organizations s ON s.id = p.store_org_id
    WHERE d.status = 'IN_TRANSIT' AND p.consignor_org_id = @org_id::uuid AND d.dispatched_at <= @transit_task_before::timestamptz
    UNION ALL
    SELECT (CASE WHEN ct.recorder_org_id = @org_id::uuid THEN 'COUNT_WAITING' ELSE 'COUNT_REVIEW' END),
        ct.id, ct.number, (CASE WHEN p.store_org_id = @org_id::uuid THEN c.name ELSE s.name END), 0,
        ct.received_at + interval '48 hours'
    FROM counts ct
    JOIN partnerships p ON p.id = ct.partnership_id
    JOIN organizations c ON c.id = p.consignor_org_id
    JOIN organizations s ON s.id = p.store_org_id
    WHERE ct.status = 'RECORDED' AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
    UNION ALL
    SELECT (CASE WHEN pr.awaiting_org_id = @org_id::uuid THEN 'PROPOSAL_REPLY' ELSE 'PROPOSAL_WAITING' END),
        pr.id, pr.number, (CASE WHEN pr.store_org_id = @org_id::uuid THEN c.name ELSE s.name END), 0, pr.expires_at
    FROM proposals pr
    JOIN organizations c ON c.id = pr.consignor_org_id
    JOIN organizations s ON s.id = pr.store_org_id
    WHERE pr.status = 'OPEN' AND @org_id::uuid IN (pr.consignor_org_id, pr.store_org_id)
    UNION ALL
    SELECT (CASE WHEN p.consignor_org_id = @org_id::uuid THEN 'PAYMENT_REVIEW' ELSE 'PAYMENT_WAITING' END),
        st.id, st.number, (CASE WHEN p.store_org_id = @org_id::uuid THEN c.name ELSE s.name END), pay.amount,
        pay.created_at + interval '72 hours'
    FROM payments pay
    JOIN settlements st ON st.id = pay.settlement_id
    JOIN partnerships p ON p.id = pay.partnership_id
    JOIN organizations c ON c.id = p.consignor_org_id
    JOIN organizations s ON s.id = p.store_org_id
    WHERE pay.status = 'PENDING_CONFIRMATION' AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
    UNION ALL
    SELECT 'SETTLEMENT_PAY', st.id, st.number, c.name, st.amount_due - st.paid_total,
        ((st.due_date + 1)::timestamp AT TIME ZONE s.timezone)::timestamptz
    FROM settlements st
    JOIN partnerships p ON p.id = st.partnership_id
    JOIN organizations c ON c.id = p.consignor_org_id
    JOIN organizations s ON s.id = p.store_org_id
    WHERE st.status IN ('ISSUED', 'PARTIALLY_PAID') AND p.store_org_id = @org_id::uuid
    UNION ALL
    SELECT (CASE
            WHEN dp.status = 'ESCALATED' THEN 'DISPUTE_ESCALATED'
            WHEN (dp.status = 'OPEN') = ((CASE WHEN p.store_org_id = @org_id::uuid THEN 'STORE' ELSE 'CONSIGNOR' END) = dp.respondent_side)
                THEN 'DISPUTE_RESPOND'
            ELSE 'DISPUTE_WAITING' END),
        dp.id, dp.number, (CASE WHEN p.store_org_id = @org_id::uuid THEN c.name ELSE s.name END), 0,
        COALESCE(dp.respond_by, dp.escalated_at + interval '14 days')
    FROM disputes dp
    JOIN partnerships p ON p.id = dp.partnership_id
    JOIN organizations c ON c.id = p.consignor_org_id
    JOIN organizations s ON s.id = p.store_org_id
    WHERE dp.status IN ('OPEN', 'COUNTERED', 'ESCALATED') AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
    UNION ALL
    SELECT (CASE WHEN dp.status = 'REQUESTED' THEN 'PLAN_ANSWER' ELSE 'PLAN_PROPOSAL_REPLY' END),
        dp.id, dp.number, (CASE WHEN dp.store_org_id = @org_id::uuid THEN c.name ELSE s.name END), 0,
        COALESCE(dp.answer_by, dp.proposed_start, dp.window_start)
    FROM delivery_plans dp
    JOIN organizations c ON c.id = dp.consignor_org_id
    JOIN organizations s ON s.id = dp.store_org_id
    WHERE (dp.status = 'REQUESTED' AND dp.store_org_id = @org_id::uuid)
        OR (dp.status = 'RESCHEDULE_PROPOSED' AND dp.consignor_org_id = @org_id::uuid)
    UNION ALL
    SELECT 'FAILED_DELIVERY_REVIEW', fd.id, 'antar gagal', c.name, fd.fee_amount, fd.recorded_at + interval '72 hours'
    FROM failed_deliveries fd
    JOIN partnerships p ON p.id = fd.partnership_id
    JOIN organizations c ON c.id = p.consignor_org_id
    WHERE fd.status = 'RECORDED' AND p.store_org_id = @org_id::uuid
) tasks
ORDER BY due_at
LIMIT 200;

-- name: ListJastipTasks :many
SELECT * FROM (
    SELECT 'JASTIP_PAYMENT_REVIEW'::text AS kind, o.id AS subject_id, o.number, u.full_name::text AS partner_name, pay.amount,
        (CASE WHEN o.status = 'AGREED' THEN o.upfront_due_at ELSE pay.created_at + interval '7 days' END)::timestamptz AS due_at
    FROM jastip_payments pay
    JOIN jastip_orders o ON o.id = pay.order_id
    JOIN jastip_sessions js ON js.id = o.session_id
    JOIN users u ON u.id = o.buyer_user_id
    WHERE pay.kind = 'PAYMENT' AND pay.status = 'PENDING_CONFIRMATION' AND js.jastiper_org_id = @org_id::uuid
    UNION ALL
    SELECT 'JASTIP_REFUND_PAY', o.id, o.number, u.full_name, 0, o.refund_due_at
    FROM jastip_orders o
    JOIN jastip_sessions js ON js.id = o.session_id
    JOIN users u ON u.id = o.buyer_user_id
    WHERE o.refund_due_at IS NOT NULL AND js.jastiper_org_id = @org_id::uuid
        AND NOT EXISTS (SELECT 1 FROM jastip_payments r WHERE r.order_id = o.id AND r.kind = 'REFUND' AND r.status = 'PENDING_CONFIRMATION')
    UNION ALL
    SELECT (CASE WHEN o.buyer_user_id = @user_id::uuid THEN 'JASTIP_LINE_APPROVAL' ELSE 'JASTIP_LINE_WAITING' END),
        o.id, o.number, (CASE WHEN o.buyer_user_id = @user_id::uuid THEN org.name ELSE u.full_name END), COALESCE(l.approval_total, 0), l.approval_due_at
    FROM jastip_order_lines l
    JOIN jastip_orders o ON o.id = l.order_id
    JOIN jastip_sessions js ON js.id = o.session_id
    JOIN organizations org ON org.id = js.jastiper_org_id
    JOIN users u ON u.id = o.buyer_user_id
    WHERE l.status = 'AWAITING_APPROVAL' AND (o.buyer_user_id = @user_id::uuid OR js.jastiper_org_id = @org_id::uuid)
    UNION ALL
    SELECT (CASE WHEN o.buyer_user_id = @user_id::uuid THEN 'JASTIP_BILL_REVIEW' ELSE 'JASTIP_BILL_WAITING' END),
        o.id, o.number, (CASE WHEN o.buyer_user_id = @user_id::uuid THEN org.name ELSE u.full_name END), COALESCE(o.bill_total, 0),
        o.bill_issued_at + interval '48 hours'
    FROM jastip_orders o
    JOIN jastip_sessions js ON js.id = o.session_id
    JOIN organizations org ON org.id = js.jastiper_org_id
    JOIN users u ON u.id = o.buyer_user_id
    WHERE o.status = 'BILLED' AND (o.buyer_user_id = @user_id::uuid OR js.jastiper_org_id = @org_id::uuid)
    UNION ALL
    SELECT 'JASTIP_UPFRONT_PAY', o.id, o.number, org.name, o.upfront, o.upfront_due_at
    FROM jastip_orders o
    JOIN jastip_sessions js ON js.id = o.session_id
    JOIN organizations org ON org.id = js.jastiper_org_id
    WHERE o.status = 'AGREED' AND o.buyer_user_id = @user_id::uuid
        AND NOT EXISTS (SELECT 1 FROM jastip_payments p WHERE p.order_id = o.id AND p.status IN ('PENDING_CONFIRMATION', 'CONFIRMED'))
) tasks
ORDER BY due_at
LIMIT 200;
