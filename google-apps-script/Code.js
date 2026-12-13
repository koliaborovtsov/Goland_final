const DEFAULT_API_BASE = 'http://localhost:8080';

function getConfig() {
  const scriptProps = PropertiesService.getScriptProperties();
  const apiBase = scriptProps.getProperty('API_BASE') || DEFAULT_API_BASE;
  const token = PropertiesService.getUserProperties().getProperty('FINAPP_TOKEN');
  if (!token) {
    throw new Error('Сначала выполните FinApp → Настроить подключение');
  }
  return { apiBase: apiBase.replace(/\/$/, ''), token: token };
}

function setupConnection() {
  const ui = SpreadsheetApp.getUi();
  const apiResponse = ui.prompt('Настройка FinApp', 'URL API:', ui.ButtonSet.OK_CANCEL);
  if (apiResponse.getSelectedButton() !== ui.Button.OK) return;
  const emailResponse = ui.prompt('Настройка FinApp', 'Email:', ui.ButtonSet.OK_CANCEL);
  if (emailResponse.getSelectedButton() !== ui.Button.OK) return;
  const passwordResponse = ui.prompt('Настройка FinApp', 'Пароль:', ui.ButtonSet.OK_CANCEL);
  if (passwordResponse.getSelectedButton() !== ui.Button.OK) return;

  const apiBase = apiResponse.getResponseText().trim().replace(/\/$/, '');
  const response = UrlFetchApp.fetch(apiBase + '/api/auth/login', {
    method: 'post',
    contentType: 'application/json',
    payload: JSON.stringify({
      email: emailResponse.getResponseText().trim(),
      password: passwordResponse.getResponseText(),
    }),
    muteHttpExceptions: true,
  });
  if (response.getResponseCode() !== 200) {
    throw new Error('Не удалось войти: ' + response.getContentText());
  }
  const data = JSON.parse(response.getContentText());
  PropertiesService.getScriptProperties().setProperty('API_BASE', apiBase);
  PropertiesService.getUserProperties().setProperty('FINAPP_TOKEN', data.token);
  ui.alert('Подключение настроено');
}

function onOpen() {
  SpreadsheetApp.getUi()
    .createMenu('FinApp')
    .addItem('Настроить подключение', 'setupConnection')
    .addItem('Добавить транзакцию из строки', 'addTransactionFromRow')
    .addItem('Добавить бюджет из строки', 'addBudgetFromRow')
    .addItem('Отчёт за месяц → лист Report', 'writeReport')
    .addToUi();
}

/** Ожидает на активном листе колонки: amount, category, description, date (YYYY-MM-DD) */
function addTransactionFromRow() {
  const config = getConfig();
  const sh = SpreadsheetApp.getActiveSheet();
  const row = sh.getActiveRange().getRow();
  const [amount, category, description, date] = sh.getRange(row, 1, 1, 4).getValues()[0];
  const payload = { amount: Number(amount), category: String(category),
                    description: String(description), date: String(date) };
  const resp = UrlFetchApp.fetch(config.apiBase + '/api/transactions', {
    method: 'post', contentType: 'application/json',
    headers: { Authorization: 'Bearer ' + config.token },
    payload: JSON.stringify(payload), muteHttpExceptions: true,
  });
  SpreadsheetApp.getUi().alert(resp.getResponseCode() + '\n' + resp.getContentText());
}

function addBudgetFromRow() {
  const config = getConfig();
  const sh = SpreadsheetApp.getActiveSheet();
  const row = sh.getActiveRange().getRow();
  const [category, limit, period] = sh.getRange(row, 1, 1, 3).getValues()[0];
  const resp = UrlFetchApp.fetch(config.apiBase + '/api/budgets', {
    method: 'post',
    contentType: 'application/json',
    headers: { Authorization: 'Bearer ' + config.token },
    payload: JSON.stringify({ category: String(category), limit: Number(limit), period: String(period) }),
    muteHttpExceptions: true,
  });
  SpreadsheetApp.getUi().alert(resp.getResponseCode() + '\n' + resp.getContentText());
}

function writeReport() {
  const config = getConfig();
  const sheetName = 'Report';
  const ss = SpreadsheetApp.getActiveSpreadsheet();
  let sh = ss.getSheetByName(sheetName) || ss.insertSheet(sheetName);
  const now = new Date();
  const from = new Date(now.getFullYear(), now.getMonth(), 1);
  const to   = new Date(now.getFullYear(), now.getMonth() + 1, 0);
  const f = Utilities.formatDate(from, Session.getScriptTimeZone(), 'yyyy-MM-dd');
  const t = Utilities.formatDate(to,   Session.getScriptTimeZone(), 'yyyy-MM-dd');

  const url = config.apiBase + '/api/reports/summary?from=' + f + '&to=' + t;
  const resp = UrlFetchApp.fetch(url, {
    headers: { Authorization: 'Bearer ' + config.token },
    muteHttpExceptions: true,
  });
  if (resp.getResponseCode() !== 200) {
    throw new Error('Не удалось получить отчёт: ' + resp.getContentText());
  }
  const data = JSON.parse(resp.getContentText());

  sh.clear();
  sh.appendRow(['category', 'total', 'budget_limit', 'budget_percent']);
  data.categories.forEach(c =>
    sh.appendRow([c.category, c.total, c.budget_limit, c.budget_percent]));
  sh.appendRow(['TOTAL', data.total, '', '']);
  sh.appendRow(['cache_hit', data.cache_hit]);
}