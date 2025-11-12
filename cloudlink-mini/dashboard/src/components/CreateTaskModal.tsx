import { useState } from 'react'
import { X, Upload, FileText, Image, Loader } from 'lucide-react'

interface CreateTaskModalProps {
  apiUrl: string
  onClose: () => void
  onTaskCreated: () => void
}

export default function CreateTaskModal({ apiUrl, onClose, onTaskCreated }: CreateTaskModalProps) {
  const [taskType, setTaskType] = useState<'sha256' | 'resize'>('sha256')
  const [file, setFile] = useState<File | null>(null)
  const [uploading, setUploading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files && e.target.files[0]) {
      setFile(e.target.files[0])
      setError(null)
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    
    if (!file) {
      setError('Please select a file')
      return
    }

    setUploading(true)
    setError(null)

    try {
      // Step 1: Create task and get upload URL
      const createResponse = await fetch(`${apiUrl}/tasks`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          type: taskType,
          filename: file.name,
          contentType: file.type || 'application/octet-stream'
        })
      })

      if (!createResponse.ok) {
        throw new Error('Failed to create task')
      }

      const { uploadUrl } = await createResponse.json()

      // Step 2: Upload file to S3
      const uploadResponse = await fetch(uploadUrl, {
        method: 'PUT',
        headers: {
          'Content-Type': file.type || 'application/octet-stream',
        },
        body: file
      })

      if (!uploadResponse.ok) {
        throw new Error('Failed to upload file')
      }

      // Success!
      onTaskCreated()
      
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create task')
      setUploading(false)
    }
  }

  return (
    <div className="fixed inset-0 bg-black/50 backdrop-blur-sm flex items-center justify-center z-50 p-4">
      <div className="bg-slate-800 rounded-lg shadow-xl max-w-md w-full border border-slate-700">
        {/* Header */}
        <div className="flex items-center justify-between p-6 border-b border-slate-700">
          <h2 className="text-xl font-semibold text-white">Create Task</h2>
          <button
            onClick={onClose}
            className="text-slate-400 hover:text-white transition-colors"
          >
            <X className="w-6 h-6" />
          </button>
        </div>

        {/* Form */}
        <form onSubmit={handleSubmit} className="p-6 space-y-6">
          {/* Task Type */}
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-3">
              Task Type
            </label>
            <div className="grid grid-cols-2 gap-3">
              <button
                type="button"
                onClick={() => setTaskType('sha256')}
                className={`p-4 rounded-lg border-2 transition-all ${
                  taskType === 'sha256'
                    ? 'border-primary-500 bg-primary-500/10'
                    : 'border-slate-700 bg-slate-900/50 hover:border-slate-600'
                }`}
              >
                <FileText className={`w-8 h-8 mx-auto mb-2 ${
                  taskType === 'sha256' ? 'text-primary-400' : 'text-slate-400'
                }`} />
                <p className={`text-sm font-medium ${
                  taskType === 'sha256' ? 'text-white' : 'text-slate-400'
                }`}>
                  SHA256 Hash
                </p>
              </button>

              <button
                type="button"
                onClick={() => setTaskType('resize')}
                className={`p-4 rounded-lg border-2 transition-all ${
                  taskType === 'resize'
                    ? 'border-primary-500 bg-primary-500/10'
                    : 'border-slate-700 bg-slate-900/50 hover:border-slate-600'
                }`}
              >
                <Image className={`w-8 h-8 mx-auto mb-2 ${
                  taskType === 'resize' ? 'text-primary-400' : 'text-slate-400'
                }`} />
                <p className={`text-sm font-medium ${
                  taskType === 'resize' ? 'text-white' : 'text-slate-400'
                }`}>
                  Resize Image
                </p>
              </button>
            </div>
          </div>

          {/* File Upload */}
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">
              Input File
            </label>
            <div className="relative">
              <input
                type="file"
                onChange={handleFileChange}
                className="hidden"
                id="file-upload"
                accept={taskType === 'resize' ? 'image/*' : '*'}
              />
              <label
                htmlFor="file-upload"
                className="flex items-center justify-center w-full p-6 border-2 border-dashed border-slate-700 rounded-lg cursor-pointer hover:border-slate-600 transition-colors bg-slate-900/50"
              >
                <div className="text-center">
                  <Upload className="w-8 h-8 text-slate-400 mx-auto mb-2" />
                  {file ? (
                    <>
                      <p className="text-sm text-white font-medium">{file.name}</p>
                      <p className="text-xs text-slate-400 mt-1">
                        {(file.size / 1024).toFixed(1)} KB
                      </p>
                    </>
                  ) : (
                    <>
                      <p className="text-sm text-slate-400">Click to upload file</p>
                      <p className="text-xs text-slate-500 mt-1">
                        {taskType === 'resize' ? 'Images only' : 'Any file type'}
                      </p>
                    </>
                  )}
                </div>
              </label>
            </div>
          </div>

          {/* Task Description */}
          <div className="bg-slate-900/50 rounded-lg p-4 border border-slate-700">
            <p className="text-sm text-slate-300">
              {taskType === 'sha256' ? (
                <>
                  <span className="font-semibold">SHA256:</span> Computes the SHA256 hash of the uploaded file.
                  The hash will be saved to a text file.
                </>
              ) : (
                <>
                  <span className="font-semibold">Resize:</span> Resizes the uploaded image to 512x512 pixels
                  while maintaining aspect ratio. Output will be a JPEG file.
                </>
              )}
            </p>
          </div>

          {/* Error */}
          {error && (
            <div className="bg-red-500/10 border border-red-500/50 rounded-lg p-3">
              <p className="text-sm text-red-400">{error}</p>
            </div>
          )}

          {/* Actions */}
          <div className="flex items-center justify-end space-x-3">
            <button
              type="button"
              onClick={onClose}
              disabled={uploading}
              className="px-4 py-2 text-slate-300 hover:text-white transition-colors disabled:opacity-50"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={!file || uploading}
              className="px-6 py-2 bg-primary-600 hover:bg-primary-700 text-white rounded-lg font-medium transition-colors disabled:opacity-50 disabled:cursor-not-allowed flex items-center space-x-2"
            >
              {uploading ? (
                <>
                  <Loader className="w-4 h-4 animate-spin" />
                  <span>Creating...</span>
                </>
              ) : (
                <span>Create Task</span>
              )}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
