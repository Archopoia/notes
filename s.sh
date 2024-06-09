# Prompt for the file to add. If "." push all
# read -p "Enter what to push: " files_to_add

# Prompt for the commit message
# read -p "Enter  commit message: " commit_message
#add $files_to_add & $commit_message to add & commit


# Add all changes to git
git add .

# Commit the changes with a message
git commit -m "Last Version"

# Push the changes to the remote repository
git push