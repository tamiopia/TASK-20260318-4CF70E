import { test, expect } from '@playwright/test';

test.describe('Case Management', () => {
  test.beforeEach(async ({ page }) => {
    // Login as admin user
    await page.goto('/login');
    await page.fill('[data-testid="email"]', 'admin@test.com');
    await page.fill('[data-testid="password"]', 'password123');
    await page.click('[data-testid="login-button"]');
    await expect(page.locator('[data-testid="dashboard"]')).toBeVisible();
  });

  test('should create a new case', async ({ page }) => {
    await page.click('[data-testid="cases-menu"]');
    await expect(page.locator('h1')).toContainText('Cases');

    // Click add case button
    await page.click('[data-testid="add-case-button"]');
    await expect(page.locator('[data-testid="case-form"]')).toBeVisible();

    // Fill case form
    await page.fill('[data-testid="case-title"]', 'Test Compliance Case');
    await page.fill('[data-testid="case-description"]', 'This is a test case for compliance verification');
    await page.selectOption('[data-testid="case-type"]', 'compliance');
    await page.selectOption('[data-testid="priority"]', 'medium');

    // Set due date
    const dueDate = new Date();
    dueDate.setDate(dueDate.getDate() + 30);
    await page.fill('[data-testid="due-date"]', dueDate.toISOString().split('T')[0]);

    // Add tags
    await page.fill('[data-testid="tags"]', 'test,compliance,verification');

    // Submit form
    await page.click('[data-testid="save-case-button"]');

    // Verify case was created
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Case created successfully');
    await expect(page.locator('[data-testid="case-list"]')).toContainText('Test Compliance Case');

    // Verify case number was generated
    const caseNumber = await page.locator('[data-testid="case-number"]').textContent();
    expect(caseNumber).toMatch(/CASE-\d{4}-\d{6}/);
  });

  test('should search and filter cases', async ({ page }) => {
    // Create multiple test cases
    await createTestCase(page, 'High Priority Case', 'compliance', 'high');
    await createTestCase(page, 'Low Priority Case', 'compliance', 'low');
    await createTestCase(page, 'Medium Priority Case', 'recruitment', 'medium');

    // Navigate to cases
    await page.click('[data-testid="cases-menu"]');

    // Test status filter
    await page.selectOption('[data-testid="status-filter"]', 'draft');
    await page.click('[data-testid="apply-filters"]');

    // Should show all draft cases
    const draftCases = page.locator('[data-testid="case-list"] >> [data-status="draft"]');
    await expect(draftCases).toHaveCount(3);

    // Test priority filter
    await page.selectOption('[data-testid="priority-filter"]', 'high');
    await page.click('[data-testid="apply-filters"]');

    // Should show only high priority cases
    const highPriorityCases = page.locator('[data-testid="case-list"] >> [data-priority="high"]');
    await expect(highPriorityCases).toHaveCount(1);
    await expect(page.locator('[data-testid="case-list"]')).toContainText('High Priority Case');

    // Test case type filter
    await page.selectOption('[data-testid="priority-filter"]', 'all');
    await page.selectOption('[data-testid="type-filter"]', 'compliance');
    await page.click('[data-testid="apply-filters"]');

    // Should show only compliance cases
    const complianceCases = page.locator('[data-testid="case-list"] >> [data-type="compliance"]');
    await expect(complianceCases).toHaveCount(2);

    // Test text search
    await page.selectOption('[data-testid="type-filter"]', 'all');
    await page.fill('[data-testid="search-input"]', 'Medium');
    await page.click('[data-testid="search-button"]');

    // Should show only matching case
    await expect(page.locator('[data-testid="case-list"]')).toContainText('Medium Priority Case');
    await expect(page.locator('[data-testid="case-list"]')).toHaveCount(1);
  });

  test('should assign and unassign cases', async ({ page }) => {
    // Create a test case
    const caseNumber = await createTestCase(page, 'Assignment Test Case', 'compliance', 'medium');

    // Navigate to case details
    await page.click(`[data-testid="case-list"] >> [data-case-number="${caseNumber}"]`);
    await expect(page.locator('[data-testid="case-details"]')).toBeVisible();

    // Assign case
    await page.click('[data-testid="assign-case-button"]');
    await expect(page.locator('[data-testid="assignment-form"]')).toBeVisible();

    await page.selectOption('[data-testid="user-select"]', 'Test User');
    await page.fill('[data-testid="assignment-reason"]', 'Assignment for testing');
    await page.fill('[data-testid="assignment-notes"]', 'Please review this case');

    await page.click('[data-testid="save-assignment-button"]');

    // Verify assignment
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Case assigned successfully');
    await expect(page.locator('[data-testid="assigned-user"]')).toContainText('Test User');
    await expect(page.locator('[data-testid="assignment-history"]')).toContainText('Assignment for testing');

    // Unassign case
    await page.click('[data-testid="unassign-case-button"]');
    await page.click('[data-testid="confirm-unassign"]');

    // Verify unassignment
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Case unassigned successfully');
    await expect(page.locator('[data-testid="assigned-user"]')).not.toBeVisible();
  });

  test('should change case status', async ({ page }) => {
    // Create a test case
    const caseNumber = await createTestCase(page, 'Status Test Case', 'compliance', 'medium');

    // Navigate to case details
    await page.click(`[data-testid="case-list"] >> [data-case-number="${caseNumber}"]`);

    // Change status to open
    await page.click('[data-testid="change-status-button"]');
    await expect(page.locator('[data-testid="status-form"]')).toBeVisible();

    await page.selectOption('[data-testid="new-status"]', 'open');
    await page.fill('[data-testid="status-reason"]', 'Opening case for investigation');

    await page.click('[data-testid="save-status-button"]');

    // Verify status change
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Status changed successfully');
    await expect(page.locator('[data-testid="case-status"]')).toContainText('open');
    await expect(page.locator('[data-testid="status-history"]')).toContainText('draft');
    await expect(page.locator('[data-testid="status-history"]')).toContainText('open');
    await expect(page.locator('[data-testid="status-history"]')).toContainText('Opening case for investigation');

    // Test invalid status transition
    await page.click('[data-testid="change-status-button"]');
    await page.selectOption('[data-testid="new-status"]', 'closed');
    await page.fill('[data-testid="status-reason"]', 'Trying to close directly');
    await page.click('[data-testid="save-status-button"]');

    // Should show validation error
    await expect(page.locator('[data-testid="error-message"]')).toContainText('invalid status transition');
  });

  test('should create and manage case comments', async ({ page }) => {
    // Create a test case
    const caseNumber = await createTestCase(page, 'Comment Test Case', 'compliance', 'medium');

    // Navigate to case details
    await page.click(`[data-testid="case-list"] >> [data-case-number="${caseNumber}"]`);

    // Add a comment
    await page.click('[data-testid="add-comment-button"]');
    await expect(page.locator('[data-testid="comment-form"]')).toBeVisible();

    await page.fill('[data-testid="comment-text"]', 'This is a test comment for the case');
    await page.selectOption('[data-testid="comment-type"]', 'note');
    await page.uncheck('[data-testid="is-internal"]');

    await page.click('[data-testid="save-comment-button"]');

    // Verify comment was added
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Comment added successfully');
    await expect(page.locator('[data-testid="comment-list"]')).toContainText('This is a test comment for the case');
    await expect(page.locator('[data-testid="comment-list"]')).toContainText('note');

    // Add an internal comment
    await page.click('[data-testid="add-comment-button"]');
    await page.fill('[data-testid="comment-text"]', 'This is an internal note');
    await page.selectOption('[data-testid="comment-type"]', 'note');
    await page.check('[data-testid="is-internal"]');

    await page.click('[data-testid="save-comment-button"]');

    // Verify internal comment
    await expect(page.locator('[data-testid="comment-list"]')).toContainText('This is an internal note');
    await expect(page.locator('[data-testid="comment-list"] >> [data-internal="true"]')).toBeVisible();

    // Test filtering comments
    await page.selectOption('[data-testid="comment-filter"]', 'public');
    await expect(page.locator('[data-testid="comment-list"]')).toContainText('This is a test comment for the case');
    await expect(page.locator('[data-testid="comment-list"]')).not.toContainText('This is an internal note');

    await page.selectOption('[data-testid="comment-filter"]', 'all');
    await expect(page.locator('[data-testid="comment-list"]')).toContainText('This is a test comment for the case');
    await expect(page.locator('[data-testid="comment-list"]')).toContainText('This is an internal note');
  });

  test('should create and manage case fees', async ({ page }) => {
    // Create a test case
    const caseNumber = await createTestCase(page, 'Fee Test Case', 'compliance', 'medium');

    // Navigate to case details
    await page.click(`[data-testid="case-list"] >> [data-case-number="${caseNumber}"]`);

    // Add a fee
    await page.click('[data-testid="add-fee-button"]');
    await expect(page.locator('[data-testid="fee-form"]')).toBeVisible();

    await page.fill('[data-testid="fee-type"]', 'processing');
    await page.fill('[data-testid="fee-description"]', 'Case processing fee');
    await page.fill('[data-testid="amount"]', '250.00');
    await page.selectOption('[data-testid="currency"]', 'USD');

    const feeDate = new Date().toISOString().split('T')[0];
    await page.fill('[data-testid="fee-date"]', feeDate);
    await page.fill('[data-testid="invoice-number"]', 'INV-001');

    await page.click('[data-testid="save-fee-button"]');

    // Verify fee was added
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Fee added successfully');
    await expect(page.locator('[data-testid="fee-list"]')).toContainText('processing');
    await expect(page.locator('[data-testid="fee-list"]')).toContainText('$250.00');
    await expect(page.locator('[data-testid="fee-list"]')).toContainText('INV-001');

    // Update fee status
    await page.click('[data-testid="fee-list"] >> [data-testid="update-fee-status"]');
    await page.selectOption('[data-testid="fee-status"]', 'approved');
    await page.fill('[data-testid="status-reason"]', 'Fee approved for payment');

    await page.click('[data-testid="save-fee-status"]');

    // Verify status update
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Fee status updated');
    await expect(page.locator('[data-testid="fee-list"] >> [data-status="approved"]')).toBeVisible();
  });

  test('should create processing records', async ({ page }) => {
    // Create a test case
    const caseNumber = await createTestCase(page, 'Processing Test Case', 'compliance', 'medium');

    // Navigate to case details
    await page.click(`[data-testid="case-list"] >> [data-case-number="${caseNumber}"]`);

    // Add processing record
    await page.click('[data-testid="add-processing-record"]');
    await expect(page.locator('[data-testid="processing-form"]')).toBeVisible();

    await page.fill('[data-testid="processing-type"]', 'review');
    await page.fill('[data-testid="processing-stage"]', 'initial');
    await page.fill('[data-testid="description"]', 'Initial review of case documents');
    await page.fill('[data-testid="processing-data"]', '{"step": 1, "completed": false}');

    await page.click('[data-testid="save-processing-record"]');

    // Verify processing record was added
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Processing record added');
    await expect(page.locator('[data-testid="processing-list"]')).toContainText('review');
    await expect(page.locator('[data-testid="processing-list"]')).toContainText('initial');
    await expect(page.locator('[data-testid="processing-list"] [data-status="pending"]')).toBeVisible();

    // Update processing record
    await page.click('[data-testid="processing-list"] >> [data-testid="start-processing"]');

    // Verify status update
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Processing started');
    await expect(page.locator('[data-testid="processing-list"] [data-status="in_progress"]')).toBeVisible();
  });

  test('should view case timeline', async ({ page }) => {
    // Create a test case with activity
    const caseNumber = await createTestCase(page, 'Timeline Test Case', 'compliance', 'medium');

    await page.click(`[data-testid="case-list"] >> [data-case-number="${caseNumber}"]`);

    // Add some activity
    await page.click('[data-testid="change-status-button"]');
    await page.selectOption('[data-testid="new-status"]', 'open');
    await page.fill('[data-testid="status-reason"]', 'Opening case');
    await page.click('[data-testid="save-status-button"]');

    await page.click('[data-testid="add-comment-button"]');
    await page.fill('[data-testid="comment-text"]', 'Timeline test comment');
    await page.click('[data-testid="save-comment-button"]');

    // View timeline
    await page.click('[data-testid="view-timeline"]');
    await expect(page.locator('[data-testid="case-timeline"]')).toBeVisible();

    // Verify timeline contains all activities
    await expect(page.locator('[data-testid="timeline"]')).toContainText('Case created');
    await expect(page.locator('[data-testid="timeline"]')).toContainText('Status changed from draft to open');
    await expect(page.locator('[data-testid="timeline"]')).toContainText('Timeline test comment');

    // Test timeline filtering
    await page.selectOption('[data-testid="timeline-filter"]', 'status_changes');
    await expect(page.locator('[data-testid="timeline"]')).toContainText('Status changed');
    await expect(page.locator('[data-testid="timeline"]')).not.toContainText('Timeline test comment');

    await page.selectOption('[data-testid="timeline-filter"]', 'all');
    await expect(page.locator('[data-testid="timeline"]')).toContainText('Status changed');
    await expect(page.locator('[data-testid="timeline"]')).toContainText('Timeline test comment');
  });

  test('should check for duplicate cases', async ({ page }) => {
    // Create first case
    await createTestCase(page, 'Duplicate Test Case', 'compliance', 'medium');

    // Try to create duplicate
    await page.click('[data-testid="cases-menu"]');
    await page.click('[data-testid="add-case-button"]');

    await page.fill('[data-testid="case-title"]', 'Duplicate Test Case');
    await page.selectOption('[data-testid="case-type"]', 'compliance');

    // Check for duplicates
    await page.click('[data-testid="check-duplicates"]');

    // Should show duplicate warning
    await expect(page.locator('[data-testid="duplicate-warning"]')).toBeVisible();
    await expect(page.locator('[data-testid="duplicate-warning"]')).toContainText('Similar case found');
    await expect(page.locator('[data-testid="similar-cases"]')).toContainText('Duplicate Test Case');

    // Should block submission for 5 minutes
    await expect(page.locator('[data-testid="save-case-button"]')).toBeDisabled();
    await expect(page.locator('[data-testid="blocked-message"]')).toContainText('blocked for 5 minutes');
  });

  test('should view case dashboard', async ({ page }) => {
    // Create test cases with different statuses
    await createTestCase(page, 'Open Case 1', 'compliance', 'high');
    const case2 = await createTestCase(page, 'Open Case 2', 'compliance', 'medium');

    // Change status of one case
    await page.click(`[data-testid="case-list"] >> [data-case-number="${case2}"]`);
    await page.click('[data-testid="change-status-button"]');
    await page.selectOption('[data-testid="new-status"]', 'open');
    await page.click('[data-testid="save-status-button"]');

    // Navigate to dashboard
    await page.click('[data-testid="dashboard-menu"]');
    await page.click('[data-testid="cases-dashboard"]');

    // Verify dashboard statistics
    await expect(page.locator('[data-testid="total-cases"]')).toContainText('2');
    await expect(page.locator('[data-testid="open-cases"]')).toContainText('1');
    await expect(page.locator('[data-testid="draft-cases"]')).toContainText('1');

    // Verify recent cases
    await expect(page.locator('[data-testid="recent-cases"]')).toContainText('Open Case 1');
    await expect(page.locator('[data-testid="recent-cases"]')).toContainText('Open Case 2');

    // Verify case type statistics
    await expect(page.locator('[data-testid="case-type-stats"]')).toContainText('compliance');
    await expect(page.locator('[data-testid="case-type-stats"]')).toContainText('100%');
  });

  test('should delete a case', async ({ page }) => {
    // Create a test case
    const caseNumber = await createTestCase(page, 'Delete Test Case', 'compliance', 'medium');

    // Navigate to case details
    await page.click(`[data-testid="case-list"] >> [data-case-number="${caseNumber}"]`);

    // Delete case
    await page.click('[data-testid="delete-case-button"]');
    await expect(page.locator('[data-testid="delete-confirmation"]')).toBeVisible();

    await page.fill('[data-testid="delete-reason"]', 'Test case deletion');
    await page.click('[data-testid="confirm-delete"]');

    // Verify deletion
    await expect(page.locator('[data-testid="success-message"]')).toContainText('Case deleted successfully');

    // Case should no longer appear in list
    await page.click('[data-testid="cases-menu"]');
    await expect(page.locator('[data-testid="case-list"]')).not.toContainText('Delete Test Case');
  });
});

// Helper function
async function createTestCase(page: any, title: string, type: string, priority: string): Promise<string> {
  await page.click('[data-testid="cases-menu"]');
  await page.click('[data-testid="add-case-button"]');

  await page.fill('[data-testid="case-title"]', title);
  await page.fill('[data-testid="case-description"]', `Description for ${title}`);
  await page.selectOption('[data-testid="case-type"]', type);
  await page.selectOption('[data-testid="priority"]', priority);

  await page.click('[data-testid="save-case-button"]');
  await expect(page.locator('[data-testid="success-message"]')).toBeVisible();

  // Get the case number from the success message or list
  const caseNumber = await page.locator('[data-testid="case-number"]').textContent();
  return caseNumber || '';
}
