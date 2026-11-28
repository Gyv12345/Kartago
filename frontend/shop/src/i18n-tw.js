// Traditional Chinese bundle derived from the zh bundle at runtime:
// character-level simplified→traditional mapping plus TW terminology
// overrides. i18n.js passes the zh bundle in (avoids circular imports).
export function deriveTw(zh) {

const S2T = {
  与: '與', 专: '專', 买: '買', 产: '產', 仅: '僅', 从: '從', 们: '們', 价: '價', 优: '優',
  会: '會', 关: '關', 册: '冊', 写: '寫', 击: '擊', 划: '劃', 别: '別', 区: '區', 单: '單',
  双: '雙', 发: '發', 号: '號', 后: '後', 员: '員', 周: '週', 国: '國', 处: '處', 备: '備',
  复: '復', 对: '對', 将: '將', 属: '屬', 库: '庫', 应: '應', 张: '張', 录: '錄', 态: '態',
  总: '總', 户: '戶', 择: '擇', 录: '錄', 态: '態', 总: '總', 户: '戶', 择: '擇', 换: '換',
  数: '數', 时: '時', 暂: '暫', 机: '機', 条: '條', 栈: '棧', 汇: '匯', 没: '沒', 现: '現',
  电: '電', 码: '碼', 确: '確', 种: '種', 称: '稱', 筛: '篩', 签: '簽', 类: '類', 紧: '緊',
  约: '約', 线: '線', 绍: '紹', 结: '結', 绝: '絕', 统: '統', 编: '編', 联: '聯', 荐: '薦',
  获: '獲', 见: '見', 规: '規', 计: '計', 订: '訂', 认: '認', 记: '記', 评: '評', 该: '該',
  详: '詳', 语: '語', 说: '說', 请: '請', 谢: '謝', 账: '帳', 货: '貨', 质: '質', 购: '購',
  车: '車', 转: '轉', 软: '軟', 输: '輸', 过: '過', 还: '還', 进: '進', 递: '遞', 邮: '郵',
  银: '銀', 销: '銷', 锁: '鎖', 闭: '閉', 问: '問', 间: '間', 审: '審',
  选: '選', 随: '隨', 页: '頁', 顶: '頂', 题: '題', 颜: '顏', 额: '額', 详: '詳', 语: '語',
  务: '務', 补: '補', 费: '費', 资: '資', 运: '運', 阅: '閱', 细: '細', 隐: '隱',
  无: '無', 点: '點',
}

// TW terminology overrides (applied after the char map).
const TERMS = [
  ['軟件', '軟體'],
  ['默認', '預設'],
  ['短信', '簡訊'],
  ['數據', '資料'],
  ['信息', '資訊'],
  ['服務器', '伺服器'],
]

function s2t(s) {
  let o = String(s)
  o = o.replace(/[\u4e00-\u9fff]/g, (c) => S2T[c] || c)
  for (const [a, b] of TERMS) o = o.split(a).join(b)
  return o
}

function convert(node) {
  if (typeof node === 'string') return s2t(node)
  if (Array.isArray(node)) return node.map(convert)
  if (node && typeof node === 'object') {
    const out = {}
    for (const [k, v] of Object.entries(node)) out[k] = convert(v)
    return out
  }
  return node
}

  return convert(zh)
}

