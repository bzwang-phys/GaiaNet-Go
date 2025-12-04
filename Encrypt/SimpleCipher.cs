using System.Linq;
using System.Security.Cryptography;
using System.Text;

namespace GaiaNet.Encrypt
{
    class SimpleCipher
    {
        private byte[] encodePassword;
        private byte[] decodePassword;

        public SimpleCipher(string passwd)
        {
            this.encodePassword = GetPasswd(passwd);
            this.decodePassword = new byte[encodePassword.Length];
            for (int i = 0; i < encodePassword.Length; i++){
                this.decodePassword[encodePassword[i]] = (byte)i;
            }
        }


        public void Encode(byte[] bs)
        {
            for (int i = 0; i < bs.Length; i++){
                bs[i] = encodePassword[bs[i]];
            }
        }

        public void Decode(byte[] bs)
        {
            for (int i = 0; i < bs.Length; i++){
                bs[i] = decodePassword[bs[i]];
            }
        }


        private byte[] GetPasswd(string passwd)
        {// From a string, get 256 bytes by applying sha256 function eight times, then remove the duplicates,
         // and concatenate the other excluded numbers. Finally get a random and nonredundant 0-256 numbers.

            byte[] passwdBytes = Encoding.UTF8.GetBytes(passwd);
            SHA256 sha256 = SHA256.Create();
            byte[] hashBytes = sha256.ComputeHash(passwdBytes);
            for (int i = 0; i < 7; i++){
                hashBytes = hashBytes.Concat(sha256.ComputeHash(hashBytes)).ToArray();
            }

            int[] intArray = hashBytes.Distinct().Select(b => (int)b).ToArray();
            int[] missingNumbers = Enumerable.Range(0, 256).Except(intArray).ToArray();
            int[] passwdArray = intArray.Concat(missingNumbers).ToArray();

            byte[] bytePasswdArray = passwdArray.Select(i => (byte)i).ToArray();

            return bytePasswdArray;
        }


    }
    
}
