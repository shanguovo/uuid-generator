import './style.css';

// Import the GenerateUUIDs function from Go backend
import { GenerateUUIDs } from '../wailsjs/go/main/App';

// Get DOM elements
const countInput = document.getElementById('count');
const versionSelect = document.getElementById('version');
const generateBtn = document.getElementById('generateBtn');
const resultDiv = document.getElementById('result');

// Handle generate button click
generateBtn.addEventListener('click', async () => {
    // Get form values
    const count = parseInt(countInput.value);
    const version = versionSelect.value;
    const format = document.querySelector('input[name="format"]:checked').value;

    // Validate count
    if (!count || count < 1 || count > 1000000) {
        showResult('请输入有效的数量 (1-1,000,000)', 'error');
        return;
    }

    // Disable button and show loading
    generateBtn.disabled = true;
    generateBtn.innerHTML = '<span class="loading"></span>生成中...';
    resultDiv.className = 'result';
    resultDiv.textContent = '';

    try {
        // Call backend function
        const result = await GenerateUUIDs({
            count: count,
            version: version,
            format: format
        });

        if (result.success) {
            showResult(
                `成功生成 ${result.count.toLocaleString()} 个 UUID 并保存到:\n${result.filePath}`,
                'success'
            );
        } else {
            showResult(result.message, 'error');
        }
    } catch (error) {
        console.error('Error:', error);
        showResult('生成失败: ' + error.message, 'error');
    } finally {
        // Re-enable button
        generateBtn.disabled = false;
        generateBtn.textContent = '生成并导出';
    }
});

// Show result message
function showResult(message, type) {
    resultDiv.textContent = message;
    resultDiv.className = `result ${type}`;
}

// Handle Enter key in count input
countInput.addEventListener('keypress', (e) => {
    if (e.key === 'Enter') {
        generateBtn.click();
    }
});

// Focus on count input
countInput.focus();
