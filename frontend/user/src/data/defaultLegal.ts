export type LegalSection = {
  id: string
  title: string
  paragraphs: string[]
  bullets?: string[]
}

export type LegalDocument = {
  updated: string
  summary: string
  sections: LegalSection[]
}

type LegalType = 'terms' | 'privacy'

const documents: Record<LegalType, Record<string, LegalDocument>> = {
  terms: {
    'zh-CN': {
      updated: '2026 年 12 月 12 日',
      summary: '本条款说明数字商品、账号与充值服务的购买、交付、使用及售后规则。下单前请重点阅读交付说明、售后边界和禁止行为。',
      sections: [
        {
          id: 'service-scope',
          title: '一、服务说明',
          paragraphs: [
            '本平台提供数字商品、软件授权、会员充值及相关账号服务的展示、下单与交付。具体商品范围、规格、适用地区、交付方式和处理时效，以商品详情页和结算页展示为准。',
            '本站是独立运营的数字商品零售平台。除商品页明确标注外，本站与所售品牌、平台或服务商不存在隶属、代理或官方合作关系。',
          ],
          bullets: [
            '自动发货商品通常在支付确认后即时交付，实际到账时间受支付通道、库存和上游处理状态影响。',
            '人工处理商品会在商品页标注预计处理时间；如遇补货、核验或上游延迟，客服会通过订单页面或预留联系方式同步进度。',
          ],
        },
        {
          id: 'account-security',
          title: '二、账号注册与安全',
          paragraphs: [
            '你应使用真实、有效且由本人控制的邮箱或第三方账号完成注册，并妥善保管登录凭证、验证码、恢复码及订单信息。',
            '通过你的账号发起的行为视为你的行为。发现账号被盗用、凭证泄露或订单异常时，应立即修改密码并联系客服；在完成身份核验前，平台可能临时限制高风险操作。',
          ],
        },
        {
          id: 'orders-payment-delivery',
          title: '三、下单、支付与交付',
          paragraphs: [
            '商品价格、库存和优惠以提交订单时的结算页为准。你应在支付前核对商品名称、规格、数量、适用账号或地区以及联系方式。因填写错误导致的交付失败，平台将协助处理，但不保证可以撤回或重新交付。',
            '支付成功并不当然代表交易已完成。订单仍需经过支付确认、风险校验和库存校验；如无法履约，平台将取消订单并原路退款，或与你协商替代方案。',
            '卡密、兑换码、授权码等敏感凭证只在订单成功页或订单详情中展示。请勿将凭证转发给他人，也不要将凭证提交给无法确认身份的第三方。',
          ],
        },
        {
          id: 'acceptance-after-sales',
          title: '四、验收与售后规则',
          paragraphs: [
            '收到数字商品后，请尽快完成验收并保留订单号、异常提示和相关截图。出现无法兑换、规格不符、重复扣款或商品描述明显不一致时，应在交付后 24 小时内通过订单页或客服渠道提交售后。',
            '数字商品具有即时交付、可复制和可消耗的特点。除商品存在质量问题、交付内容与描述不符，或法律另有强制性规定外，已完成交付、绑定、激活或使用的数字商品原则上不支持无理由退款。',
          ],
          bullets: [
            '可退款情形：订单未交付或交付失败、卡密或兑换码无效且无法补发、商品规格或数量与页面描述不一致、重复扣款。核实后优先补发或换货，无法补发时按原支付方式退款。',
            '不予退款情形：买家误购、填错账号或地区、设备或网络环境不兼容、自行修改或转卖凭证、违反第三方平台规则导致封禁或限制，以及商品页明确标注“不保证找回”“掉粉不售后”等风险提示的情形。',
            '账号类商品以商品页标注的质保范围为准。未标注质保期的，交付后 24 小时内可提交可复现的登录或规格问题；超过时限，或凭证已被修改、绑定、转卖、共享的，按商品页规则处理。',
            '售后处理：核实后优先补发或换货；无法补发时按原支付方式退回，到账时间以支付渠道为准。使用账户余额支付的，退款退回账户余额。',
            '提交售后时请提供订单号、问题描述、可复现的截图或录屏，并保持凭证未被修改。恶意退款、拒付或伪造凭证的，平台有权拒绝售后并限制账号。',
          ],
        },
        {
          id: 'prohibited-conduct',
          title: '五、使用限制与禁止行为',
          paragraphs: [
            '你应遵守适用法律、支付渠道规则以及商品所涉第三方平台的服务条款。不得利用本站从事违法、欺诈、洗钱、侵权、绕过风控或其他损害他人权益的活动。',
          ],
          bullets: [
            '不得批量爬取、扫描、压测或干扰本站及上游系统的正常运行。',
            '不得伪造支付结果、恶意拒付、滥用退款机制或使用盗刷、赃款等非法资金交易。',
            '不得将购买的商品用于违法经营、冒充他人、传播恶意软件或规避第三方平台的安全限制。',
            '不得转售来源不明、已绑定他人身份或明确禁止转让的账号与凭证。',
          ],
        },
        {
          id: 'risk-notice',
          title: '六、风险提示与责任边界',
          paragraphs: [
            '第三方平台可能调整区域限制、风控策略、服务价格或账号规则，相关变化不由本站控制。商品页会尽量提示已知限制，但你仍应在购买前确认自身网络环境、设备条件和第三方平台规则。',
            '因不可抗力、支付通道故障、上游服务中断、网络攻击、监管要求或用户自身原因导致的延迟、数据丢失或服务不可用，平台将在合理范围内协助恢复或补救，但在法律允许的范围内不承担间接损失。',
          ],
        },
        {
          id: 'changes-termination',
          title: '七、协议变更与终止',
          paragraphs: [
            '平台可能根据业务、支付渠道或法律要求更新本条款，并在本页面公布最新版本。涉及重大权利义务变化的，会通过站点公告等合理方式提示。更新后继续使用本站，视为接受更新后的条款。',
            '如你违反本条款、存在高风险交易、侵害他人权益或法律法规要求停止服务，平台可暂停或终止相关订单、账号功能及服务，并保留依法追究责任的权利。',
          ],
        },
        {
          id: 'contact',
          title: '八、联系方式',
          paragraphs: [
            '对本条款、订单或售后有疑问，请通过站点页脚公布的客服渠道联系我们，并提供订单号、注册邮箱和必要的问题说明。我们会在合理时间内处理。',
          ],
        },
      ],
    },
    'zh-TW': {
      updated: '2026 年 12 月 12 日',
      summary: '本條款說明數位商品、帳號與儲值服務的購買、交付、使用及售後規則。下單前請重點閱讀交付說明、售後邊界和禁止行為。',
      sections: [
        {
          id: 'service-scope',
          title: '一、服務說明',
          paragraphs: [
            '本平台提供數位商品、軟體授權、會員儲值及相關帳號服務的展示、下單與交付。具體商品範圍、規格、適用地區、交付方式和處理時效，以商品詳情頁和結算頁展示為準。',
            '本站是獨立運營的數位商品零售平台。除商品頁明確標註外，本站與所售品牌、平台或服務商不存在隸屬、代理或官方合作關係。',
          ],
          bullets: [
            '自動發貨商品通常在付款確認後即時交付，實際到帳時間受支付通道、庫存和上游處理狀態影響。',
            '人工處理商品會在商品頁標註預計處理時間；如遇補貨、核驗或上游延遲，客服會透過訂單頁面或預留聯絡方式同步進度。',
          ],
        },
        {
          id: 'account-security',
          title: '二、帳號註冊與安全',
          paragraphs: [
            '你應使用真實、有效且由本人控制的行動電話或第三方帳號完成註冊，並妥善保管登入憑證、驗證碼、恢復碼及訂單資訊。',
            '透過你的帳號發起的行為視為你的行為。發現帳號被盜用、憑證洩露或訂單異常時，應立即修改密碼並聯絡客服；在完成身分核驗前，平台可能臨時限制高風險操作。',
          ],
        },
        {
          id: 'orders-payment-delivery',
          title: '三、下單、付款與交付',
          paragraphs: [
            '商品價格、庫存和優惠以提交訂單時的結算頁為準。你應在付款前核對商品名稱、規格、數量、適用帳號或地區以及聯絡方式。因填寫錯誤導致的交付失敗，平台將協助處理，但不保證可以撤回或重新交付。',
            '付款成功並不當然代表交易已完成。訂單仍需經過付款確認、風險校驗和庫存校驗；如無法履約，平台將取消訂單並原路退款，或與你協商替代方案。',
            '卡密、兌換碼、授權碼等敏感憑證只在訂單成功頁或訂單詳情中展示。請勿將憑證轉發給他人，也不要提交給無法確認身分的第三方。',
          ],
        },
        {
          id: 'acceptance-after-sales',
          title: '四、驗收與售後規則',
          paragraphs: [
            '收到數位商品後，請儘快完成驗收並保留訂單號、異常提示和相關截圖。出現無法兌換、規格不符、重複扣款或商品描述明顯不一致時，應在交付後 24 小時內透過訂單頁或客服管道提交售後。',
            '數位商品具有即時交付、可複製和可消耗的特點。除商品存在品質問題、交付內容與描述不符，或法律另有強制性規定外，已完成交付、綁定、啟用或使用的數位商品原則上不支援無理由退款。',
          ],
          bullets: [
            '可退款情形：訂單未交付或交付失敗、卡密或兌換碼無效且無法補發、商品規格或數量與頁面描述不一致、重複扣款。核實後優先補發或換貨，無法補發時按原付款方式退款。',
            '不予退款情形：買家誤購、填錯帳號或地區、裝置或網路環境不相容、自行修改或轉賣憑證、違反第三方平台規則導致封鎖或限制，以及商品頁明確標註「不保證找回」「掉粉不售後」等風險提示的情形。',
            '帳號類商品以商品頁標註的保固範圍為準。未標註保固期的，交付後 24 小時內可提交可重現的登入或規格問題；超過時限，或憑證已被修改、綁定、轉賣、共享的，按商品頁規則處理。',
            '售後處理：核實後優先補發或換貨；無法補發時按原付款方式退回，到帳時間以付款管道為準。使用帳戶餘額付款的，退款退回帳戶餘額。',
            '提交售後時請提供訂單號、問題描述、可重現的截圖或錄影，並保持憑證未被修改。惡意退款、拒付或偽造憑證的，平台有權拒絕售後並限制帳號。',
          ],
        },
        {
          id: 'prohibited-conduct',
          title: '五、使用限制與禁止行為',
          paragraphs: [
            '你應遵守適用法律、支付渠道規則以及商品所涉第三方平台的服務條款。不得利用本站從事違法、詐欺、洗錢、侵權、繞過風控或其他損害他人權益的活動。',
          ],
          bullets: [
            '不得批次爬取、掃描、壓測或干擾本站及上游系統的正常運行。',
            '不得偽造付款結果、惡意拒付、濫用退款機制或使用盜刷、贓款等非法資金交易。',
            '不得將購買的商品用於違法經營、冒充他人、傳播惡意軟體或規避第三方平台的安全限制。',
            '不得轉售來源不明、已綁定他人身分或明確禁止轉讓的帳號與憑證。',
          ],
        },
        {
          id: 'risk-notice',
          title: '六、風險提示與責任邊界',
          paragraphs: [
            '第三方平台可能調整區域限制、風控策略、服務價格或帳號規則，相關變化不由本站控制。商品頁會盡量提示已知限制，但你仍應在購買前確認自身網路環境、裝置條件和第三方平台規則。',
            '因不可抗力、支付通道故障、上游服務中斷、網路攻擊、監管要求或使用者自身原因導致的延遲、資料遺失或服務不可用，平台將在合理範圍內協助恢復或補救，但在法律允許的範圍內不承擔間接損失。',
          ],
        },
        {
          id: 'changes-termination',
          title: '七、協議變更與終止',
          paragraphs: [
            '平台可能根據業務、支付渠道或法律要求更新本條款，並在本頁面公布最新版本。涉及重大權利義務變化的，會透過站點公告等合理方式提示。更新後繼續使用本站，視為接受更新後的條款。',
            '如你違反本條款、存在高風險交易、侵害他人權益或法律法規要求停止服務，平台可暫停或終止相關訂單、帳號功能及服務，並保留依法追究責任的權利。',
          ],
        },
        {
          id: 'contact',
          title: '八、聯絡方式',
          paragraphs: [
            '對本條款、訂單或售後有疑問，請透過站點頁尾公布的客服渠道聯絡我們，並提供訂單號、註冊信箱和必要的問題說明。我們會在合理時間內處理。',
          ],
        },
      ],
    },
    'en-US': {
      updated: 'December 12, 2026',
      summary: 'These terms explain how digital goods, accounts, and top-up services are purchased, delivered, used, and supported. Please review delivery details, after-sales limits, and prohibited conduct before ordering.',
      sections: [
        {
          id: 'service-scope',
          title: '1. Service Scope',
          paragraphs: [
            'The platform lists, sells, and delivers digital goods, software licenses, membership top-ups, and related account services. The product page and checkout page define the applicable scope, specifications, regions, delivery method, and processing time.',
            'This site is an independently operated digital-goods store. Unless expressly stated on a product page, it is not affiliated with, authorized by, or acting as an official agent for the brands, platforms, or providers referenced by the products.',
          ],
          bullets: [
            'Automatically delivered products are generally issued after payment confirmation. Actual arrival time may depend on the payment channel, stock, and upstream processing status.',
            'Manually processed products display an estimated processing time. If restocking, verification, or upstream delays occur, support will provide updates through the order page or the contact details you supplied.',
          ],
        },
        {
          id: 'account-security',
          title: '2. Accounts and Security',
          paragraphs: [
            'You must register with a valid email address or third-party account that you control, and you must protect your login credentials, verification codes, recovery codes, and order information.',
            'Activity initiated through your account is treated as your activity. If you suspect unauthorized access, credential disclosure, or an abnormal order, change your login credential immediately and contact support. We may temporarily restrict high-risk actions while identity verification is completed.',
          ],
        },
        {
          id: 'orders-payment-delivery',
          title: '3. Orders, Payment, and Delivery',
          paragraphs: [
            'Product prices, availability, and discounts are determined by the checkout page at the time the order is submitted. Confirm the product, specification, quantity, applicable account or region, and contact information before paying. We will help investigate delivery failures caused by incorrect details, but cannot guarantee that an order can be withdrawn or redelivered.',
            'Successful payment does not by itself complete the transaction. Orders remain subject to payment confirmation, risk checks, and inventory checks. If fulfillment is unavailable, we will cancel and refund the order through the original payment route or discuss an alternative with you.',
            'Codes, redemption keys, and license keys are displayed only on the order success page or order details. Do not forward them to others or provide them to any third party whose identity you cannot verify.',
          ],
        },
        {
          id: 'acceptance-after-sales',
          title: '4. Acceptance and After-Sales Rules',
          paragraphs: [
            'Inspect digital goods promptly after delivery and retain the order number, error messages, and relevant screenshots. If a product cannot be redeemed, does not match its description, is charged more than once, or otherwise differs materially from the listing, submit an after-sales request through the order page or support channel within 24 hours of delivery.',
            'Digital goods are delivered instantly and may be copied or consumed. Unless a product is defective, differs materially from its description, or applicable law requires otherwise, delivered, bound, activated, or used digital goods are generally not eligible for a change-of-mind refund.',
          ],
          bullets: [
            'Refundable cases: the order was not delivered or delivery failed, the code is invalid and cannot be replaced, the product or quantity materially differs from the listing, or the buyer was charged more than once. After verification we prioritize replacement or re-delivery, and refund through the original payment method if replacement is impossible.',
            'Non-refundable cases: change of mind, wrong account or region entered by the buyer, incompatible device or network, user modification or resale of credentials, suspension or restriction caused by violating third-party platform rules, and cases expressly marked on the product page (for example, no recovery guarantee or no after-sales for follower loss).',
            'Account products follow the warranty scope stated on the product page. If no warranty period is stated, reproducible login or specification issues may be reported within 24 hours of delivery. Claims after that window, or where credentials have been modified, bound, resold, or shared, are handled according to the product page rules.',
            'After-sales handling: verified claims are handled by replacement or re-delivery first. If replacement is unavailable, the amount is refunded through the original payment method, subject to the payment channel processing time. Payments made from account balance are refunded to the balance.',
            'To submit a claim, provide the order number, a description, and reproducible screenshots or screen recordings, and keep the credentials unchanged. We may reject claims and restrict accounts for malicious refunds, chargebacks, or forged evidence.',
          ],
        },
        {
          id: 'prohibited-conduct',
          title: '5. Restrictions and Prohibited Conduct',
          paragraphs: [
            'You must comply with applicable law, payment-channel rules, and the terms of any third-party platform associated with a product. You may not use this site for unlawful activity, fraud, money laundering, infringement, circumvention of risk controls, or any conduct that harms others.',
          ],
          bullets: [
            'Do not scrape, scan, stress test, or otherwise interfere with this site or its upstream systems.',
            'Do not forge payment results, initiate malicious chargebacks, abuse refunds, or transact with stolen funds.',
            'Do not use purchased products for unlawful business activity, impersonation, malware distribution, or circumvention of third-party security controls.',
            'Do not resell accounts or credentials of unknown origin, bound to another person, or subject to a no-transfer restriction.',
          ],
        },
        {
          id: 'risk-notice',
          title: '6. Risk Notice and Liability',
          paragraphs: [
            'Third-party platforms may change regional restrictions, risk controls, pricing, or account rules without our control. Product pages aim to disclose known limitations, but you remain responsible for confirming your network environment, device compatibility, and relevant third-party rules before purchase.',
            'If force majeure, payment-channel failure, upstream interruption, cyberattack, regulatory action, or user-side circumstances cause delay, data loss, or unavailability, we will provide reasonable recovery assistance. To the extent permitted by law, we are not liable for indirect or consequential losses.',
          ],
        },
        {
          id: 'changes-termination',
          title: '7. Changes and Termination',
          paragraphs: [
            'We may update these terms to reflect changes in the business, payment channels, or legal requirements and will publish the latest version on this page. Material changes will be highlighted through site notices or another reasonable method. Continued use of the site after an update constitutes acceptance of the revised terms.',
            'We may suspend or terminate an order, account function, or service if you violate these terms, engage in high-risk transactions, infringe the rights of others, or if applicable law requires us to stop providing the service. We reserve all rights to pursue remedies available under law.',
          ],
        },
        {
          id: 'contact',
          title: '8. Contact',
          paragraphs: [
            'If you have questions about these terms, an order, or after-sales support, contact us through the support channel shown in the site footer. Include the order number, registered email address, and a clear description of the issue. We will respond within a reasonable time.',
          ],
        },
      ],
    },
  },
  privacy: {
    'zh-CN': {
      updated: '2026 年 12 月 5 日',
      summary: '本政策说明我们在提供数字商品与订单服务时如何处理你的账号、联系、交易和设备信息，以及你可以如何管理这些信息。',
      sections: [
        {
          id: 'information-collected',
          title: '一、我们收集的信息',
          paragraphs: [
            '为了完成注册、登录、下单、支付、交付和售后，我们会处理你主动提供的信息以及服务运行过程中产生的必要记录。',
          ],
          bullets: [
            '账号信息：注册邮箱、加密后的登录凭证、第三方登录标识、两步验证状态。',
            '交易信息：订单号、商品、金额、支付状态、交付状态、售后记录和必要的沟通内容。',
            '联系信息：你在订单或客服沟通中主动填写的邮箱、Telegram、WhatsApp 或其他联系方式。',
            '设备与日志信息：IP 地址、浏览器类型、访问时间、请求标识、错误日志和安全风控所需的设备信息。',
          ],
        },
        {
          id: 'how-we-use-information',
          title: '二、信息的使用方式',
          paragraphs: [
            '我们仅在实现服务功能、履行交易、保障安全和满足法律要求的范围内使用信息，不会将你的个人信息出售给第三方。',
          ],
          bullets: [
            '创建和管理账号，验证登录与找回密码。',
            '处理订单、支付确认、数字商品交付和售后请求。',
            '识别异常交易、防范欺诈、滥用、攻击和未授权访问。',
            '发送必要的服务通知，例如订单状态、安全提醒和协议更新。',
            '分析站点性能与故障，改进页面和客户支持流程。',
          ],
        },
        {
          id: 'cookies-storage',
          title: '三、Cookie 与本地存储',
          paragraphs: [
            '本站可能使用 Cookie、localStorage 或类似技术保存登录状态、语言、主题、购物车、公告关闭状态和安全校验信息。禁用必要存储可能导致登录、下单或订单查询无法正常工作。',
            '我们不会使用上述技术读取你设备中的其他文件。若未来引入非必要的分析或广告工具，我们会根据适用要求提供说明和选择机制。',
          ],
        },
        {
          id: 'sharing',
          title: '四、信息的共享与披露',
          paragraphs: [
            '我们仅在完成服务所必需、获得你的授权或法律要求的范围内共享必要信息。',
          ],
          bullets: [
            '支付服务商：用于创建支付、确认结果、退款和风险控制。',
            '商品供应或履约服务商：仅提供完成交付所需的订单和商品信息，不提供与履约无关的账号数据。',
            '基础设施服务商：包括服务器、数据库、日志、邮件或消息服务，用于维持系统运行。',
            '法律与安全场景：在遵守法律程序、保护用户或公众安全、处理欺诈或主张合法权利时进行必要披露。',
          ],
        },
        {
          id: 'security',
          title: '五、数据安全与保存期限',
          paragraphs: [
            '我们采用访问控制、传输加密、日志脱敏和最小权限等措施保护数据，并限制员工或服务商仅在工作需要时访问。任何系统都无法保证绝对安全，如发生可能影响你权益的安全事件，我们会按适用要求采取处置和通知措施。',
            '我们仅在提供服务、履行交易、处理争议、满足财税或法律义务所需的期限内保存信息。超过必要期限后，信息将被删除、匿名化或按法律要求归档。',
          ],
        },
        {
          id: 'your-rights',
          title: '六、你的权利',
          paragraphs: [
            '在适用法律允许的范围内，你可以请求访问、更正或删除个人信息，撤回非必要处理的同意，或要求解释信息处理方式。部分信息因交易、安全或法律义务需要必须保留，删除请求可能因此受到限制。',
            '如需行使权利，请通过站点客服渠道提交请求。为保护账号安全，我们可能需要先完成身份核验。',
          ],
        },
        {
          id: 'minors',
          title: '七、未成年人保护',
          paragraphs: [
            '本站服务面向具备相应民事行为能力的用户。未成年人应在监护人同意和指导下使用本站，不应自行购买不适宜其年龄的商品或服务。若我们发现相关账号存在风险，可能限制部分功能并联系监护人处理。',
          ],
        },
        {
          id: 'updates-contact',
          title: '八、政策更新与联系方式',
          paragraphs: [
            '我们可能根据业务变化或法律要求更新本政策，并在本页面公布最新版本。涉及重大变化时，会通过站点公告等合理方式提示。',
            '如对本政策或个人信息处理有疑问、投诉或请求，请通过站点页脚公布的客服渠道联系我们，并提供必要的账号或订单信息以便核验。',
          ],
        },
      ],
    },
    'zh-TW': {
      updated: '2026 年 12 月 5 日',
      summary: '本政策說明我們在提供數位商品與訂單服務時如何處理你的帳號、聯絡、交易和裝置資訊，以及你可以如何管理這些資訊。',
      sections: [
        {
          id: 'information-collected',
          title: '一、我們收集的資訊',
          paragraphs: [
            '為了完成註冊、登入、下單、付款、交付和售後，我們會處理你主動提供的資訊以及服務運行過程中產生的必要記錄。',
          ],
          bullets: [
            '帳號資訊：註冊信箱、加密後的登入憑證、第三方登入識別、兩步驟驗證狀態。',
            '交易資訊：訂單號、商品、金額、付款狀態、交付狀態、售後記錄和必要的溝通內容。',
            '聯絡資訊：你在訂單或客服溝通中主動填寫的信箱、Telegram、WhatsApp 或其他聯絡方式。',
            '裝置與日誌資訊：IP 位址、瀏覽器類型、存取時間、請求識別、錯誤日誌和安全風控所需的裝置資訊。',
          ],
        },
        {
          id: 'how-we-use-information',
          title: '二、資訊的使用方式',
          paragraphs: [
            '我們僅在實現服務功能、履行交易、保障安全和滿足法律要求的範圍內使用資訊，不會將你的個人資訊出售給第三方。',
          ],
          bullets: [
            '建立和管理帳號，驗證登入與找回密碼。',
            '處理訂單、付款確認、數位商品交付和售後請求。',
            '識別異常交易、防範詐欺、濫用、攻擊和未授權存取。',
            '傳送必要的服務通知，例如訂單狀態、安全提醒和協議更新。',
            '分析站點效能與故障，改進頁面和客戶支援流程。',
          ],
        },
        {
          id: 'cookies-storage',
          title: '三、Cookie 與本機儲存',
          paragraphs: [
            '本站可能使用 Cookie、localStorage 或類似技術保存登入狀態、語言、主題、購物車、公告關閉狀態和安全校驗資訊。停用必要儲存可能導致登入、下單或訂單查詢無法正常工作。',
            '我們不會使用上述技術讀取你裝置中的其他檔案。若未來引入非必要的分析或廣告工具，我們會根據適用要求提供說明和選擇機制。',
          ],
        },
        {
          id: 'sharing',
          title: '四、資訊的共享與披露',
          paragraphs: [
            '我們僅在完成服務所必需、獲得你的授權或法律要求的範圍內共享必要資訊。',
          ],
          bullets: [
            '支付服務商：用於建立付款、確認結果、退款和風險控制。',
            '商品供應或履約服務商：僅提供完成交付所需的訂單和商品資訊，不提供與履約無關的帳號資料。',
            '基礎設施服務商：包括伺服器、資料庫、日誌、郵件或訊息服務，用於維持系統運行。',
            '法律與安全場景：在遵守法律程序、保護使用者或公眾安全、處理詐欺或主張合法權利時進行必要披露。',
          ],
        },
        {
          id: 'security',
          title: '五、資料安全與保存期限',
          paragraphs: [
            '我們採用存取控制、傳輸加密、日誌脫敏和最小權限等措施保護資料，並限制員工或服務商僅在工作需要時存取。任何系統都無法保證絕對安全，如發生可能影響你權益的安全事件，我們會按適用要求採取處置和通知措施。',
            '我們僅在提供服務、履行交易、處理爭議、滿足財稅或法律義務所需的期限內保存資訊。超過必要期限後，資訊將被刪除、匿名化或按法律要求歸檔。',
          ],
        },
        {
          id: 'your-rights',
          title: '六、你的權利',
          paragraphs: [
            '在適用法律允許的範圍內，你可以請求存取、更正或刪除個人資訊，撤回非必要處理的同意，或要求解釋資訊處理方式。部分資訊因交易、安全或法律義務需要必須保留，刪除請求可能因此受到限制。',
            '如需行使權利，請透過站點客服渠道提交請求。為保護帳號安全，我們可能需要先完成身分核驗。',
          ],
        },
        {
          id: 'minors',
          title: '七、未成年人保護',
          paragraphs: [
            '本站服務面向具備相應民事行為能力的用戶。未成年人應在監護人同意和指導下使用本站，不應自行購買不適宜其年齡的商品或服務。若我們發現相關帳號存在風險，可能限制部分功能並聯絡監護人處理。',
          ],
        },
        {
          id: 'updates-contact',
          title: '八、政策更新與聯絡方式',
          paragraphs: [
            '我們可能根據業務變化或法律要求更新本政策，並在本頁面公布最新版本。涉及重大變化時，會透過站點公告等合理方式提示。',
            '如對本政策或個人資訊處理有疑問、投訴或請求，請透過站點頁尾公布的客服渠道聯絡我們，並提供必要的帳號或訂單資訊以便核驗。',
          ],
        },
      ],
    },
    'en-US': {
      updated: 'December 5, 2026',
      summary: 'This policy explains how we handle account, contact, transaction, and device information when providing digital products and order services, and how you can manage that information.',
      sections: [
        {
          id: 'information-collected',
          title: '1. Information We Collect',
          paragraphs: [
            'To support registration, login, ordering, payment, delivery, and after-sales service, we process information you provide and essential records generated while the service operates.',
          ],
          bullets: [
            'Account information: registered email address, encrypted login credentials, third-party login identifiers, and two-factor authentication status.',
            'Transaction information: order number, products, amount, payment status, delivery status, after-sales records, and necessary communications.',
            'Contact information: email address, Telegram, WhatsApp, or other contact details you provide in an order or support conversation.',
            'Device and log information: IP address, browser type, access time, request identifiers, error logs, and device information needed for security and risk control.',
          ],
        },
        {
          id: 'how-we-use-information',
          title: '2. How We Use Information',
          paragraphs: [
            'We use information only to operate the service, fulfill transactions, maintain security, and comply with legal requirements. We do not sell personal information to third parties.',
          ],
          bullets: [
            'Create and manage accounts, authenticate logins, and support credential recovery.',
            'Process orders, confirm payments, deliver digital goods, and handle after-sales requests.',
            'Detect abnormal transactions and prevent fraud, abuse, attacks, and unauthorized access.',
            'Send essential service notices such as order status, security alerts, and policy updates.',
            'Analyze site performance and failures and improve pages and customer-support workflows.',
          ],
        },
        {
          id: 'cookies-storage',
          title: '3. Cookies and Local Storage',
          paragraphs: [
            'The site may use cookies, localStorage, or similar technologies to retain login state, language, theme, cart contents, announcement dismissal, and security verification information. Disabling essential storage may prevent login, checkout, or order lookup from working correctly.',
            'These technologies are not used to read unrelated files on your device. If non-essential analytics or advertising tools are introduced, we will provide appropriate information and choices as required.',
          ],
        },
        {
          id: 'sharing',
          title: '4. Sharing and Disclosure',
          paragraphs: [
            'We share only the information necessary to provide the service, act with your authorization, or meet legal requirements.',
          ],
          bullets: [
            'Payment providers: to create payments, confirm results, issue refunds, and manage risk.',
            'Product suppliers or fulfillment providers: only order and product information required for delivery, not unrelated account data.',
            'Infrastructure providers: hosting, database, logging, email, or messaging services used to operate the platform.',
            'Legal and security cases: disclosure when required by legal process, to protect users or public safety, to address fraud, or to establish legal rights.',
          ],
        },
        {
          id: 'security',
          title: '5. Security and Retention',
          paragraphs: [
            'We use access controls, encrypted transmission, log redaction, and least-privilege practices, and limit access by staff and providers to what is necessary for their work. No system can guarantee absolute security. If an incident may affect your rights, we will take appropriate response and notification measures as required.',
            'We retain information only for as long as necessary to provide the service, fulfill transactions, resolve disputes, and meet tax, accounting, or legal obligations. After that period, information is deleted, anonymized, or archived as required by law.',
          ],
        },
        {
          id: 'your-rights',
          title: '6. Your Rights',
          paragraphs: [
            'To the extent permitted by applicable law, you may request access to, correction of, or deletion of personal information, withdraw consent for non-essential processing, or request an explanation of how information is processed. Some information must be retained for transaction, security, or legal reasons, which may limit a deletion request.',
            'Submit requests through the support channel shown on the site. We may need to verify your identity first to protect the account.',
          ],
        },
        {
          id: 'minors',
          title: '7. Minors',
          paragraphs: [
            'The service is intended for users with the legal capacity to enter into the relevant transactions. Minors should use the site only with the consent and guidance of a parent or guardian and should not independently purchase products or services unsuitable for their age. If we identify a risk involving such an account, we may restrict certain functions and contact the guardian.',
          ],
        },
        {
          id: 'updates-contact',
          title: '8. Updates and Contact',
          paragraphs: [
            'We may update this policy to reflect business or legal changes and will publish the latest version on this page. Material changes will be highlighted through site notices or another reasonable method.',
            'If you have questions, complaints, or requests concerning this policy or personal information, contact us through the support channel in the site footer and provide the account or order information needed for verification.',
          ],
        },
      ],
    },
  },
}

export function getDefaultLegal(type: LegalType, locale: string): LegalDocument {
  const localized = documents[type][locale]
  return localized || documents[type]['zh-CN'] as LegalDocument
}
