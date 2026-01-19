const API_URL = 'http://localhost:8080/api';

const state = {
  users: [],
  groups: [],
  currentGroup: null
};


function showToast(message, type = 'success') {
  const toast = document.getElementById('toast');
  toast.textContent = message;
  toast.className = `toast ${type} show`;

  setTimeout(() => {
    toast.classList.remove('show');
  }, 3000);
}

function formatDate(dateString) {
  const date = new Date(dateString);
  return date.toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  });
}

function formatCurrency(amount) {
  return `$${parseFloat(amount).toFixed(2)}`;
}

async function apiCall(endpoint, method = 'GET', data = null) {
  const options = {
    method,
    headers: {
      'Content-Type': 'application/json'
    }
  };

  console.log(endpoint)

  if (data) {
    options.body = JSON.stringify(data);
  }

  try {
    const response = await fetch(`${API_URL}${endpoint}`, options);

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.error || 'API request failed');
    }

    return await response.json();
  } catch (error) {
    showToast(error.message, 'error');
    throw error;
  }
}


async function loadUsers() {
  try {
    state.users = await apiCall('/users');
    renderUsers();
    updateUserSelects();
  } catch (error) {
    console.error('Failed to load users:', error);
  }
}

function renderUsers() {
  const container = document.getElementById('users-list');

  if (state.users.length === 0) {
    container.innerHTML = '<div class="empty-state">No users yet</div>';
    return;
  }

  container.innerHTML = state.users.map(user => `
        <div class="list-item">
            <h3>${user.name}</h3>
            <p>📧 ${user.email}</p>
            <div class="meta">
                <small>Joined: ${formatDate(user.created_at)}</small>
                <button class="btn btn-danger" onclick="deleteUser(${user.id})">Delete</button>
            </div>
        </div>
    `).join('');
}

async function createUser(e) {
  e.preventDefault();

  const name = document.getElementById('user-name').value;
  const email = document.getElementById('user-email').value;

  try {
    await apiCall('/users', 'POST', { name, email });
    showToast('User created successfully!');
    e.target.reset();
    loadUsers();
  } catch (error) {
    console.error('Failed to create user:', error);
  }
}

async function deleteUser(id) {
  if (!confirm('Are you sure you want to delete this user?')) return;

  try {
    await apiCall(`/users/${id}`, 'DELETE');
    showToast('User deleted successfully!');
    loadUsers();
  } catch (error) {
    console.error('Failed to delete user:', error);
  }
}

function updateUserSelects() {
  const selects = [
    'group-creator',
    'member-user',
    'expense-payer',
    'settlement-payer',
    'settlement-receiver'
  ];

  selects.forEach(id => {
    const select = document.getElementById(id);
    const currentValue = select.value;
    select.innerHTML = '<option value="">Select User</option>' +
      state.users.map(user =>
        `<option value="${user.id}">${user.name}</option>`
      ).join('');
    if (currentValue) select.value = currentValue;
  });
}


async function loadGroups() {
  try {
    state.groups = await apiCall('/groups');
    renderGroups();
    updateGroupSelects();
  } catch (error) {
    console.error('Failed to load groups:', error);
  }
}

function renderGroups() {
  const container = document.getElementById('groups-list');

  if (state.groups.length === 0) {
    container.innerHTML = '<div class="empty-state">No groups yet</div>';
    return;
  }

  container.innerHTML = state.groups.map(group => `
        <div class="list-item">
            <h3>${group.name}</h3>
            <p>${group.description || 'No description'}</p>
            <div class="meta">
                <small>Created: ${formatDate(group.created_at)}</small>
                <button class="btn btn-secondary" onclick="viewGroupMembers(${group.id})">View Members</button>
            </div>
        </div>
    `).join('');
}

async function createGroup(e) {
  e.preventDefault();

  const name = document.getElementById('group-name').value;
  const description = document.getElementById('group-description').value;
  const created_by = parseInt(document.getElementById('group-creator').value);

  try {
    await apiCall('/groups', 'POST', { name, description, created_by });
    showToast('Group created successfully!');
    e.target.reset();
    loadGroups();
  } catch (error) {
    console.error('Failed to create group:', error);
  }
}

async function addMember(e) {
  e.preventDefault();

  const group_id = parseInt(document.getElementById('member-group').value);
  const user_id = parseInt(document.getElementById('member-user').value);

  try {
    await apiCall('/groups/members', 'POST', { group_id, user_id });
    showToast('Member added successfully!');
    e.target.reset();
  } catch (error) {
    console.error('Failed to add member:', error);
  }
}

async function viewGroupMembers(groupId) {
  try {
    const members = await apiCall(`/groups/${groupId}/members`);
    const group = state.groups.find(g => g.id === groupId);

    const membersList = members.map(m => m.name).join(', ') || 'No members';
    alert(`Members of "${group.name}":\n\n${membersList}`);
  } catch (error) {
    console.error('Failed to load members:', error);
  }
}

function updateGroupSelects() {
  const selects = [
    'member-group',
    'expense-group',
    'view-expenses-group',
    'balance-group',
    'settlement-group',
    'view-settlements-group'
  ];

  selects.forEach(id => {
    const select = document.getElementById(id);
    const currentValue = select.value;
    select.innerHTML = '<option value="">Select Group</option>' +
      state.groups.map(group =>
        `<option value="${group.id}">${group.name}</option>`
      ).join('');
    if (currentValue) select.value = currentValue;
  });
}


async function loadGroupMembers(groupId) {
  try {
    const members = await apiCall(`/groups/${groupId}/members`);
    renderSplitMembers(members);

    const payerSelect = document.getElementById('expense-payer');
    payerSelect.innerHTML = '<option value="">Who Paid?</option>' +
      members.map(m => `<option value="${m.id}">${m.name}</option>`).join('');
  } catch (error) {
    console.error('Failed to load group members:', error);
  }
}

function renderSplitMembers(members) {
  const container = document.getElementById('split-members');
  container.innerHTML = members.map(member => `
        <div class="split-member">
            <input type="checkbox" id="split-${member.id}" value="${member.id}" checked>
            <label for="split-${member.id}">${member.name}</label>
            <input type="number" id="amount-${member.id}" placeholder="Amount" step="0.01" min="0">
        </div>
    `).join('');
}

async function createExpense(e) {
  e.preventDefault();

  const group_id = parseInt(document.getElementById('expense-group').value);
  const description = document.getElementById('expense-description').value;
  const amount = parseFloat(document.getElementById('expense-amount').value);
  const paid_by = parseInt(document.getElementById('expense-payer').value);

  const splitMembers = document.querySelectorAll('#split-members input[type="checkbox"]:checked');
  const split_among = [];

  for (const checkbox of splitMembers) {
    const userId = parseInt(checkbox.value);
    const amountInput = document.getElementById(`amount-${userId}`);
    const shareAmount = parseFloat(amountInput.value) || (amount / splitMembers.length);

    split_among.push({
      user_id: userId,
      share_amount: shareAmount
    });
  }

  const totalSplit = split_among.reduce((sum, s) => sum + s.share_amount, 0);
  if (Math.abs(totalSplit - amount) > 0.01) {
    showToast('Split amounts must equal total amount!', 'error');
    return;
  }

  try {
    await apiCall('/expenses', 'POST', {
      group_id,
      paid_by,
      amount,
      description,
      split_among
    });
    showToast('Expense added successfully!');
    e.target.reset();
    document.getElementById('split-members').innerHTML = '';
  } catch (error) {
    console.error('Failed to create expense:', error);
  }
}

async function viewExpenses() {
  const groupId = document.getElementById('view-expenses-group').value;
  if (!groupId) {
    showToast('Please select a group', 'error');
    return;
  }

  try {
    const expenses = await apiCall(`/expenses?group_id=${groupId}`);
    renderExpenses(expenses);
  } catch (error) {
    console.error('Failed to load expenses:', error);
  }
}

function renderExpenses(expenses) {
  const container = document.getElementById('expenses-list');

  if (expenses.length === 0) {
    container.innerHTML = '<div class="empty-state">No expenses yet</div>';
    return;
  }

  container.innerHTML = expenses.map(expense => {
    const payer = state.users.find(u => u.id === expense.paid_by);
    return `
            <div class="list-item">
                <h3>${expense.description}</h3>
                <p> Amount: <strong>${formatCurrency(expense.amount)}</strong></p>
                <p> Paid by: ${payer ? payer.name : 'Unknown'}</p>
                <div class="meta">
                    <small>${formatDate(expense.created_at)}</small>
                </div>
            </div>
        `;
  }).join('');
}


async function viewBalances() {
  const groupId = document.getElementById('balance-group').value;
  if (!groupId) {
    showToast('Please select a group', 'error');
    return;
  }
  console.log(groupId)

  try {
    const balances = await apiCall(`/balances/group/${groupId}`);
    renderBalances(balances);
  } catch (error) {
    console.error('Failed to load balances:', error);
  }
}

function renderBalances(balances) {
  const container = document.getElementById('balances-list');

  if (balances.length === 0) {
    container.innerHTML = '<div class="empty-state">No balances yet</div>';
    return;
  }

  container.innerHTML = balances.map(balance => {
    const user = state.users.find(u => u.id === balance.user_id);
    const balanceClass = balance.net_balance > 0 ? 'balance-positive' :
      balance.net_balance < 0 ? 'balance-negative' : 'balance-zero';
    const balanceText = balance.net_balance > 0 ? 'gets back' :
      balance.net_balance < 0 ? 'owes' : 'settled up';

    return `
            <div class="list-item">
                <h3>${user ? user.name : 'Unknown User'}</h3>
                <p class="${balanceClass}">
                    ${balanceText}: <strong>${formatCurrency(Math.abs(balance.net_balance))}</strong>
                </p>
                <div class="meta">
                    <small>Updated: ${formatDate(balance.updated_at)}</small>
                </div>
            </div>
        `;
  }).join('');
}

async function createSettlement(e) {
  e.preventDefault();

  const group_id = parseInt(document.getElementById('settlement-group').value);
  const payer_id = parseInt(document.getElementById('settlement-payer').value);
  const receiver_id = parseInt(document.getElementById('settlement-receiver').value);
  const amount = parseFloat(document.getElementById('settlement-amount').value);

  if (payer_id === receiver_id) {
    showToast('Payer and receiver must be different!', 'error');
    return;
  }

  try {
    await apiCall('/settlements', 'POST', {
      group_id,
      payer_id,
      receiver_id,
      amount
    });
    showToast('Settlement recorded successfully!');
    e.target.reset();
  } catch (error) {
    console.error('Failed to create settlement:', error);
  }
}

async function viewSettlements() {
  const groupId = document.getElementById('view-settlements-group').value;
  if (!groupId) {
    showToast('Please select a group', 'error');
    return;
  }

  try {
    const settlements = await apiCall(`/settlements/group/${groupId}`);
    renderSettlements(settlements);
  } catch (error) {
    console.error('Failed to load settlements:', error);
  }
}

function renderSettlements(settlements) {
  const container = document.getElementById('settlements-list');

  if (settlements.length === 0) {
    container.innerHTML = '<div class="empty-state">No settlements yet</div>';
    return;
  }

  container.innerHTML = settlements.map(settlement => {
    const payer = state.users.find(u => u.id === settlement.payer_id);
    const receiver = state.users.find(u => u.id === settlement.receiver_id);

    return `
            <div class="list-item">
                <h3>${formatCurrency(settlement.amount)}</h3>
                <p>From: ${payer ? payer.name : 'Unknown'}</p>
                <p>To: ${receiver ? receiver.name : 'Unknown'}</p>
                <div class="meta">
                    <small>${formatDate(settlement.settled_at)}</small>
                </div>
            </div>
        `;
  }).join('');
}


function setupTabs() {
  const tabs = document.querySelectorAll('.tab');
  const tabContents = document.querySelectorAll('.tab-content');

  tabs.forEach(tab => {
    tab.addEventListener('click', () => {
      const targetTab = tab.dataset.tab;

      tabs.forEach(t => t.classList.remove('active'));
      tabContents.forEach(tc => tc.classList.remove('active'));

      tab.classList.add('active');
      document.getElementById(`${targetTab}-tab`).classList.add('active');
    });
  });
}

function setupEventListeners() {
  document.getElementById('create-user-form').addEventListener('submit', createUser);
  document.getElementById('refresh-users').addEventListener('click', loadUsers);

  document.getElementById('create-group-form').addEventListener('submit', createGroup);
  document.getElementById('add-member-form').addEventListener('submit', addMember);
  document.getElementById('refresh-groups').addEventListener('click', loadGroups);

  document.getElementById('create-expense-form').addEventListener('submit', createExpense);
  document.getElementById('expense-group').addEventListener('change', (e) => {
    if (e.target.value) {
      loadGroupMembers(parseInt(e.target.value));
    }
  });
  document.getElementById('view-expenses').addEventListener('click', viewExpenses);

  document.getElementById('expense-amount').addEventListener('input', (e) => {
    const amount = parseFloat(e.target.value) || 0;
    const checked = document.querySelectorAll('#split-members input[type="checkbox"]:checked');
    const perPerson = amount / checked.length;

    checked.forEach(checkbox => {
      const userId = checkbox.value;
      const amountInput = document.getElementById(`amount-${userId}`);
      if (amountInput) {
        amountInput.value = perPerson.toFixed(2);
      }
    });
  });

  document.getElementById('view-balances').addEventListener('click', viewBalances);

  document.getElementById('create-settlement-form').addEventListener('submit', createSettlement);
  document.getElementById('settlement-group').addEventListener('change', async (e) => {
    if (e.target.value) {
      const members = await apiCall(`/groups/${e.target.value}/members`);
      const payerSelect = document.getElementById('settlement-payer');
      const receiverSelect = document.getElementById('settlement-receiver');

      const options = members.map(m => `<option value="${m.id}">${m.name}</option>`).join('');
      payerSelect.innerHTML = '<option value="">Who is Paying?</option>' + options;
      receiverSelect.innerHTML = '<option value="">Who is Receiving?</option>' + options;
    }
  });
  document.getElementById('view-settlements').addEventListener('click', viewSettlements);
}
async function init() {
  setupTabs();
  setupEventListeners();

  await loadUsers();
  await loadGroups();

  showToast('Welcome to Splitwise! 🎉');
}

document.addEventListener('DOMContentLoaded', init);