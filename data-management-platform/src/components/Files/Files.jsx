import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import ApiClient from '../../utils/api';
import '../../styles/components.css';

const Files = () => {
    const [files, setFiles] = useState([]);
    const [loading, setLoading] = useState(true);
    const navigate = useNavigate();

    useEffect(() => {
        loadFiles();
    }, []);

    const loadFiles = async () => {
        try {
            // Get files from the API
            const response = await ApiClient.getTables();
            setFiles(response.tables || []);
        } catch (error) {
            console.error('Failed to load files:', error);
            setFiles([]); // Show empty instead of examples
        } finally {
            setLoading(false);
        }
    };

    const handleUploadNew = () => {
        navigate('/excel-processor');
    };

    const handleCreateFolder = () => {
        alert('Create folder functionality would be implemented in a full version');
    };

    const handleDownload = (file) => {
        // In a real implementation, this would download the file
        alert(`Download functionality would download: ${file.original_name || file.filename}`);
    };

    const handleDelete = async (fileId, tableName) => {
        if (window.confirm('Are you sure you want to delete this file?')) {
            try {
                // Delete the table via API
                await ApiClient.deleteFile(tableName);
                // Reload files list after deletion
                await loadFiles();
            } catch (error) {
                console.error('Failed to delete file:', error);
                alert('Failed to delete file');
            }
        }
    };

    // Function to determine file type based on extension
    const getFileType = (filename) => {
        if (!filename) return 'file';
        const ext = filename.split('.').pop().toLowerCase();
        if (['xlsx', 'xls', 'csv'].includes(ext)) return 'spreadsheet';
        if (['pdf'].includes(ext)) return 'document';
        if (['zip', 'rar', '7z'].includes(ext)) return 'archive';
        if (['json', 'xml', 'yml', 'yaml'].includes(ext)) return 'config';
        return 'file';
    };

    // Function to get icon based on file type
    const getFileIcon = (filename) => {
        const type = getFileType(filename);
        const icons = {
            spreadsheet: '📊',
            document: '📄',
            archive: '📦',
            config: '⚙️',
            file: '📁'
        };
        return icons[type] || '📁';
    };

    // Function to format file size (for now using row count as proxy)
    const formatFileSize = (rowCount) => {
        if (rowCount === undefined) return 'N/A';
        return `${rowCount} rows`;
    };

    // Function to format date
    const formatDate = (dateString) => {
        if (!dateString) return 'N/A';
        const date = new Date(dateString);
        return date.toLocaleDateString();
    };

    return (
        <div className="page-content">
            <header className="page-header">
                <h1>Файлы</h1>
                <p>Управление файлами данных и документами</p>
            </header>

            <div className="files-actions">
                <button className="btn-primary" onClick={handleUploadNew}>Upload New</button>
                <button className="btn-secondary" onClick={handleCreateFolder}>Create Folder</button>
            </div>

            {loading ? (
                <div className="loading">Loading files...</div>
            ) : (
                <div className="files-list-container">
                    <div className="files-header">
                        <span>Name</span>
                        <span>Type</span>
                        <span>Size</span>
                        <span>Date</span>
                        <span>Actions</span>
                    </div>
                    {files.length > 0 ? (
                        files.map((file) => (
                            <div key={file.id} className="file-row">
                                <span className="file-name">
                                    <span className="file-icon">{getFileIcon(file.original_name)}</span>
                                    {file.original_name || file.filename}
                                </span>
                                <span className="file-type">{getFileType(file.original_name)}</span>
                                <span className="file-size">{formatFileSize(file.row_count)}</span>
                                <span className="file-date">{formatDate(file.created_at)}</span>
                                <span className="file-actions">
                                    <button 
                                        className="action-btn" 
                                        onClick={() => navigate(`/table-editor/${file.table_name}`)}
                                    >
                                        Edit
                                    </button>
                                    <button 
                                        className="action-btn" 
                                        onClick={() => handleDownload(file)}
                                    >
                                        Query
                                    </button>
                                    <button 
                                        className="action-btn" 
                                        onClick={() => handleDelete(file.id, file.table_name)}
                                    >
                                        Delete
                                    </button>
                                </span>
                            </div>
                        ))
                    ) : (
                        <div className="no-data">No files found</div>
                    )}
                </div>
            )}
        </div>
    );
};

export default Files;